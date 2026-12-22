package com.configmagic.app

import android.annotation.SuppressLint
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.view.Menu
import android.view.MenuItem
import android.webkit.CookieManager
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import androidx.webkit.WebViewAssetLoader
import java.io.ByteArrayInputStream

/**
 * A shell around a WebView. Its home screen (assets/chooser.html, shared with the iOS app) lists
 * the person's projects and servers; what it opens, so sign-in, the
 * wiki, tickets and the administration site are the phone-friendly pages the server serves.
 * Only https pages are opened in the app; everything else goes to the system.
 */
class MainActivity : Activity() {

    private lateinit var web: WebView
    private lateinit var pull: SwipeRefreshLayout
    private val assetHost = "appassets.androidplatform.net"
    private val chooser = "https://$assetHost/assets/chooser.html"

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val loader = WebViewAssetLoader.Builder()
            .addPathHandler("/assets/", WebViewAssetLoader.AssetsPathHandler(this))
            .build()

        web = WebView(this)
        // Pull down at the top of a page to reload it; the menu keeps "Reload" for those
        // who do not use the gesture (or a screen reader).
        pull = SwipeRefreshLayout(this)
        pull.addView(web)
        pull.setOnRefreshListener { web.reload() }
        setContentView(pull)

        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = true // the chooser keeps its server list here
        web.settings.allowFileAccess = false
        web.settings.allowContentAccess = false
        web.settings.setSupportMultipleWindows(false)
        CookieManager.getInstance().setAcceptCookie(true)
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, true) // single sign-on

        web.webViewClient = object : WebViewClient() {
            override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? =
                api(request) ?: loader.shouldInterceptRequest(request.url)

            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val uri = request.url
                if (uri.scheme == "https") return false // stay in the app (sign-in redirects too)
                if (uri.scheme == "mailto" || uri.scheme == "tel") openOutside(uri)
                return true // plain http and any other scheme are never loaded
            }

            override fun onPageFinished(view: WebView, url: String) {
                pull.isRefreshing = false
            }

            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame && request.url.host != assetHost) {
                    view.loadUrl(chooser + "?auto=0&error=" + Uri.encode(request.url.toString()))
                }
            }
        }
        // Downloads (a tarball, a zip of the project) are handed to the browser.
        web.setDownloadListener { url, _, _, _, _ -> openOutside(Uri.parse(url)) }

        if (savedInstanceState != null) web.restoreState(savedInstanceState) else web.loadUrl(home(intent))
    }

    // The home screen, showing the project of a configmagic:// link when the app was opened by one.
    private fun home(from: Intent?): String {
        val link = from?.dataString?.let { appLinkAddress(it) } ?: return chooser
        return chooser + "?open=" + Uri.encode(link)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (intent.dataString?.startsWith("configmagic:") == true) web.loadUrl(home(intent))
    }

    // Questions from the home screen, answered here because a page cannot ask another site.
    // They only read, and a page of another site cannot read the answer (no CORS header).
    private fun api(request: WebResourceRequest): WebResourceResponse? {
        val u = request.url
        if (u.host != assetHost || u.path?.startsWith("/api/") != true) return null
        val answer = try {
            when (u.path) {
                "/api/projects" -> ServerApi.projects(u.getQueryParameter("hub"))
                "/api/feed" -> ServerApi.feed(u.getQueryParameter("base"), u.getQueryParameter("y"))
                "/api/update" -> ServerApi.latest(packageManager.getPackageInfo(packageName, 0).versionName ?: "")
                else -> return null
            }
        } catch (e: RuntimeException) {
            org.json.JSONObject().put("state", "problem")
        }
        return WebResourceResponse("application/json", "UTF-8", ByteArrayInputStream(answer.toString().toByteArray()))
    }

    private fun current(): String? = web.url?.takeIf { !it.startsWith("https://$assetHost/") }

    private fun openOutside(uri: Uri) {
        try {
            startActivity(Intent(Intent.ACTION_VIEW, uri))
        } catch (e: ActivityNotFoundException) {
        }
    }

    override fun onCreateOptionsMenu(menu: Menu): Boolean {
        menuInflater.inflate(R.menu.main, menu)
        return true
    }

    override fun onOptionsItemSelected(item: MenuItem): Boolean = when (item.itemId) {
        R.id.servers -> { web.loadUrl("$chooser?auto=0"); true }
        R.id.browser -> { current()?.let { openOutside(Uri.parse(it)) }; true }
        R.id.share -> {
            current()?.let {
                val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, it)
                startActivity(Intent.createChooser(send, null))
            }
            true
        }
        R.id.signout -> {
            // forget the sign-in kept in this app
            CookieManager.getInstance().removeAllCookies { web.loadUrl("$chooser?auto=0") }
            CookieManager.getInstance().flush()
            true
        }
        R.id.reload -> { web.reload(); true }
        else -> super.onOptionsItemSelected(item)
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        when {
            web.canGoBack() -> web.goBack()
            web.url?.startsWith("https://$assetHost/") == false -> web.loadUrl("$chooser?auto=0")
            else -> super.onBackPressed()
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        web.saveState(outState)
    }

    override fun onPause() {
        CookieManager.getInstance().flush() // keep the sign-in across restarts
        super.onPause()
    }
}
