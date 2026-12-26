import SwiftUI
import WebKit

/// A thin shell around a WKWebView. It shows the bundled server chooser (chooser.html, shared
/// with the Android app), then the ConfigMagic server the person picked, so sign-in, the wiki,
/// tickets and the administration site are the phone-friendly pages the server serves.
/// Only https pages are opened in the app; everything else goes to the system.
final class Browser: NSObject, ObservableObject, WKNavigationDelegate, WKScriptMessageHandler {
    let web: WKWebView
    private let chooser: URL
    private let defaults = UserDefaults.standard
    private let keys = ["configmagic.servers", "configmagic.last", "configmagic.lang"]

    override init() {
        chooser = Bundle.main.url(forResource: "chooser", withExtension: "html")!

        // A bundled page has no durable localStorage in WKWebView, so the chooser mirrors its
        // two values to the app (message handler "cm") and the app puts them back on load.
        let json: (String) -> String = { s in
            (try? JSONEncoder().encode(s)).flatMap { String(data: $0, encoding: .utf8) } ?? "\"\""
        }
        var restore = ""
        for k in keys {
            if let v = defaults.string(forKey: k) {
                restore += "try{localStorage.setItem(\(json(k)),\(json(v)))}catch(e){}"
            }
        }
        let content = WKUserContentController()
        content.addUserScript(WKUserScript(
            source: "if(location.protocol==='file:'){" + restore + "}",
            injectionTime: .atDocumentStart, forMainFrameOnly: true))

        let config = WKWebViewConfiguration()
        config.userContentController = content
        web = WKWebView(frame: .zero, configuration: config)
        super.init()
        content.add(self, name: "cm")
        web.navigationDelegate = self
        web.allowsBackForwardNavigationGestures = true
        // Pull down at the top of a page to reload it; the toolbar button stays too.
        let pull = UIRefreshControl()
        pull.addTarget(self, action: #selector(pulled), for: .valueChanged)
        web.scrollView.refreshControl = pull
        showChooser(auto: true)
    }

    @objc private func pulled() {
        web.reload()
    }

    private func endPull() {
        web.scrollView.refreshControl?.endRefreshing()
    }

    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        endPull()
    }

    func webView(_ webView: WKWebView, didFail navigation: WKNavigation!, withError error: Error) {
        endPull()
    }

    func showChooser(auto: Bool, error: String? = nil) {
        var fragment: [String] = []
        if let v = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String {
            fragment.append("v=" + (v.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? ""))
        }
        if !auto { fragment.append("auto=0") }
        if let e = error {
            fragment.append("error=" + (e.addingPercentEncoding(withAllowedCharacters: .alphanumerics) ?? ""))
        }
        var c = URLComponents(url: chooser, resolvingAgainstBaseURL: false)!
        c.fragment = fragment.isEmpty ? nil : fragment.joined(separator: "&")
        web.loadFileURL(c.url ?? chooser, allowingReadAccessTo: chooser.deletingLastPathComponent())
    }

    // The chooser saves its server list here. Only the bundled page may write it, never a server.
    func userContentController(_ uc: WKUserContentController, didReceive m: WKScriptMessage) {
        guard m.frameInfo.request.url?.isFileURL == true,
              let d = m.body as? [String: String], let k = d["k"], let v = d["v"],
              keys.contains(k) else { return }
        if v.isEmpty { defaults.removeObject(forKey: k) } else { defaults.set(String(v.prefix(100_000)), forKey: k) }
    }

    func webView(_ webView: WKWebView, decidePolicyFor navigationAction: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let url = navigationAction.request.url else { decisionHandler(.cancel); return }
        switch url.scheme {
        case "https", "about":
            decisionHandler(.allow) // stay in the app, sign-in redirects included
        case "file":
            decisionHandler(url.path == chooser.path ? .allow : .cancel)
        case "mailto", "tel", "configmagic": // a configmagic link comes back through onOpenURL
            UIApplication.shared.open(url)
            decisionHandler(.cancel)
        default: // plain http and anything else is never loaded
            decisionHandler(.cancel)
        }
    }

    // Downloads (a tarball, a zip of the project) are handed to the system.
    func webView(_ webView: WKWebView, decidePolicyFor navigationResponse: WKNavigationResponse,
                 decisionHandler: @escaping (WKNavigationResponsePolicy) -> Void) {
        if !navigationResponse.canShowMIMEType, let url = navigationResponse.response.url {
            UIApplication.shared.open(url)
            decisionHandler(.cancel)
        } else {
            decisionHandler(.allow)
        }
    }

    func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation!, withError error: Error) {
        endPull()
        let e = error as NSError
        if e.code == NSURLErrorCancelled { return }
        if let url = e.userInfo[NSURLErrorFailingURLErrorKey] as? URL, url.scheme == "https" {
            showChooser(auto: false, error: url.absoluteString)
        }
    }
}

struct WebContainer: UIViewRepresentable {
    let web: WKWebView
    func makeUIView(context: Context) -> WKWebView { web }
    func updateUIView(_ uiView: WKWebView, context: Context) {}
}

struct ContentView: View {
    @StateObject private var browser = Browser()
    @State private var linked: URL? // from a configmagic:// link, until the person answers

    var body: some View {
        NavigationStack {
            WebContainer(web: browser.web)
                .ignoresSafeArea(edges: .bottom)
                .navigationTitle("ConfigMagic")
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .navigationBarLeading) {
                        Button { browser.showChooser(auto: false) } label: { Image(systemName: "server.rack") }
                            .accessibilityLabel(Text("Servers"))
                    }
                    ToolbarItem(placement: .navigationBarTrailing) {
                        Button { browser.web.reload() } label: { Image(systemName: "arrow.clockwise") }
                            .accessibilityLabel(Text("Reload"))
                    }
                }
        }
        .onOpenURL { linked = appLinkAddress($0.absoluteString) }
        // anyone can write a link: nothing is opened until the person has seen the address
        .alert("Open this address?",
               isPresented: Binding(get: { linked != nil }, set: { if !$0 { linked = nil } }),
               presenting: linked) { url in
            Button("Open") { browser.web.load(URLRequest(url: url)) }
            Button("Cancel", role: .cancel) {}
        } message: { url in
            Text(url.absoluteString)
        }
    }
}
