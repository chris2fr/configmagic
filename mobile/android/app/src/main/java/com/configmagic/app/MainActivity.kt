package com.configmagic.app

import android.annotation.SuppressLint
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient

/**
 * The desktop app's interface on the phone: the same program (`configmagic gui`, with Fossil)
 * runs inside the app and serves this WebView on 127.0.0.1. There is nothing to keep in step:
 * what the desktop shows, the phone shows.
 */
class MainActivity : Activity() {

    private lateinit var web: WebView

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        web = WebView(this)
        setContentView(web)
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = true
        web.settings.allowFileAccess = false
        web.settings.allowContentAccess = false
        web.addJavascriptInterface(Shell(), "cmAndroid")
        web.webViewClient = object : WebViewClient() {
            // only our own server is shown here; everything else goes to the phone
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                if (request.url.host == "127.0.0.1") return false
                openOutside(request.url)
                return true
            }
        }
        start(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (link(intent) != null) {
            Engine.stop() // the program takes a link when it starts
            start(intent)
        }
    }

    private fun link(from: Intent?): String? = from?.dataString?.takeIf { it.startsWith("configmagic:") }

    private fun start(from: Intent?) {
        Engine.start(applicationContext, link(from), { url -> runOnUiThread { web.loadUrl(url) } },
            { url -> runOnUiThread { openOutside(Uri.parse(url)) } },
            { why -> runOnUiThread { web.loadData(Uri.encode(getString(R.string.stopped) + "\n" + why), "text/plain; charset=utf-8", null) } })
    }

    private fun openOutside(uri: Uri) {
        if (uri.scheme != "https" && uri.scheme != "http" && uri.scheme != "mailto") return
        try {
            startActivity(Intent(Intent.ACTION_VIEW, uri))
        } catch (e: ActivityNotFoundException) {
        }
    }

    // window.open for the interface (only our own pages are ever loaded here)
    private inner class Shell {
        @JavascriptInterface
        fun open(url: String) = runOnUiThread { openOutside(Uri.parse(url)) }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        if (web.canGoBack()) web.goBack() else moveTaskToBack(true)
    }
}
