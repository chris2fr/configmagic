package com.configmagic.app

import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.view.Gravity
import android.view.Menu
import android.view.View
import android.webkit.CookieManager
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.ScrollView
import androidx.appcompat.app.AppCompatActivity
import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat
import androidx.core.view.GravityCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.drawerlayout.widget.DrawerLayout
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import com.google.android.material.appbar.MaterialToolbar
import com.google.android.material.button.MaterialButton
import com.google.android.material.button.MaterialButtonToggleGroup
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import com.google.android.material.navigation.NavigationView
import org.json.JSONObject
import kotlin.concurrent.thread

/** A project on the server, as far as its pages and menu need it. */
data class Project(val name: String, val base: String, val admin: Boolean = false)

/**
 * A reader for the projects of a ConfigMagic server: nothing is copied to the phone. The list and
 * the menus are Android's; what a project shows is its own Fossil interface, served by the server.
 */
class MainActivity : AppCompatActivity() {

    private lateinit var drawer: DrawerLayout
    private lateinit var bar: MaterialToolbar
    private lateinit var menu: NavigationView
    private lateinit var scroll: ScrollView
    private lateinit var pull: SwipeRefreshLayout
    private lateinit var web: WebView

    /** The project being read; null on the app's own screens and on server pages. */
    private var project: Project? = null
    private var data = JSONObject()
    private var newer = ""
    private var linked: String? = null
    private var forgetHistory = false
    private var drawn = 0

    private val prefs by lazy { getSharedPreferences("configmagic", Context.MODE_PRIVATE) }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.main)
        drawer = findViewById(R.id.drawer)
        bar = findViewById(R.id.bar)
        menu = findViewById(R.id.menu)
        scroll = findViewById(R.id.scroll)
        pull = findViewById(R.id.pull)
        web = findViewById(R.id.web)
        bar.setNavigationOnClickListener { drawer.openDrawer(GravityCompat.START) }
        menu.setNavigationItemSelectedListener { item ->
            drawer.closeDrawer(GravityCompat.START)
            chosen(item.itemId)
            true
        }
        drawer.addDrawerListener(object : DrawerLayout.SimpleDrawerListener() {
            override fun onDrawerSlide(drawerView: View, slideOffset: Float) = fitLanguages()
        })
        browser()
        linked = link(intent)
        home()
        if (prefs.getBoolean("updates", true)) checkVersion()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        link(intent)?.let { linked = it; home() }
    }

    private fun link(from: Intent?): String? = from?.dataString?.let { appLinkAddress(it) }

    private fun browser() {
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = true
        web.settings.allowFileAccess = false
        web.settings.allowContentAccess = false
        web.settings.useWideViewPort = true
        web.settings.builtInZoomControls = true
        web.settings.displayZoomControls = false
        web.settings.setSupportMultipleWindows(false)
        CookieManager.getInstance().setAcceptCookie(true)
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, true) // single sign-on
        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val uri = request.url
                if (uri.scheme == "https") return false // stay in the app (sign-in redirects too)
                if (uri.scheme == "mailto" || uri.scheme == "tel") openOutside(uri)
                return true // plain http and any other scheme are never loaded
            }

            override fun onPageFinished(view: WebView, url: String) {
                pull.isRefreshing = false
                if (forgetHistory) {
                    forgetHistory = false
                    view.clearHistory() // "back" from the first page leaves the project
                }
                if (project == null) bar.title = view.title
            }

            // say which address the server did not have, so that it can be reported
            override fun onReceivedHttpError(view: WebView, request: WebResourceRequest, answer: WebResourceResponse) {
                if (request.isForMainFrame && answer.statusCode == 404) notFound(request.url.toString())
            }

            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame) say(getString(R.string.load_failed) + " " + request.url.host)
            }
        }
        // downloads (a zip of the project, an attachment) are handed to the browser
        web.setDownloadListener { url, _, _, _, _ -> openOutside(Uri.parse(url)) }
        pull.setOnRefreshListener { web.reload() }
    }

    private fun notFound(address: String) {
        MaterialAlertDialogBuilder(this).setTitle(R.string.not_found).setMessage(address)
            .setNeutralButton(R.string.adm_copy) { _, _ ->
                val clip = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                clip.setPrimaryClip(ClipData.newPlainText("address", address))
            }
            .setPositiveButton(R.string.adm_ok, null).show()
    }

    private fun version() = packageManager.getPackageInfo(packageName, 0).versionName ?: ""

    private fun checkVersion() {
        val current = version()
        thread {
            val latest = ServerApi.latest(current).optString("latest")
            if (isNewer(latest, current)) runOnUiThread {
                newer = latest
                if (scroll.visibility == View.VISIBLE && project == null) draw(data)
            }
        }
    }

    // ---- the app's own screens ----

    private fun column(title: String): Column {
        project = null
        drawn++
        web.stopLoading()
        pull.visibility = View.GONE
        scroll.visibility = View.VISIBLE
        bar.title = title
        bar.subtitle = null
        scroll.removeAllViews()
        return Column(this).also { scroll.addView(it) }
    }

    /** The opening screen: the list is asked of the server again each time. */
    fun home() {
        draw(JSONObject().put("state", "loading"))
        val mine = drawn
        val hub = prefs.getString("hub", "") ?: ""
        thread {
            val answer = ServerApi.projects(hub)
            runOnUiThread { if (mine == drawn) draw(answer) }
        }
    }

    /** The opening screen for an answer of the server (ServerApi.projects). */
    fun draw(answer: JSONObject) {
        data = answer
        val c = column(getString(R.string.app_name))
        buildMenu()
        if (newer.isNotEmpty()) c.button(getString(R.string.newer, newer)) { openOutside(Uri.parse(RELEASES)) }
        c.splash()
        val footer = { c.text("ConfigMagic " + version(), true).gravity = Gravity.CENTER_HORIZONTAL }
        linked?.let { address ->
            c.title(getString(R.string.linked))
            c.text(address, true)
            c.button(R.string.open, true) {
                val listed = projects().firstOrNull { baseOf(it).trimEnd('/') == address.trimEnd('/') }
                if (listed != null) openListed(listed) else open(Project(address.trimEnd('/').substringAfterLast('/'), address))
            }
        }
        c.title(getString(R.string.projects))
        when (answer.optString("state")) {
            "loading" -> c.text(getString(R.string.loading))
            "signin" -> {
                c.text(getString(R.string.signin_first))
                c.button(R.string.sign_in, true) { visit(answer.optString("signin")) }
            }
            "ok" -> {
                if (answer.optString("who").isNotEmpty()) c.text(getString(R.string.signed_as, answer.optString("who")), true)
                val list = projects()
                if (list.isEmpty()) c.text(getString(R.string.empty))
                list.forEach { p ->
                    val visitor = p.optString("role") == "visitor" && p.optString("visibility") != "public"
                    val name = p.optString("name")
                    c.button(if (visitor) name + " · " + getString(R.string.request_access) else name) { openListed(p) }
                    if (p.optString("description").isNotEmpty()) c.text(p.optString("description"), true)
                }
                c.button(R.string.reload) { home() }
            }
            else -> {
                c.text(getString(R.string.problem, answer.optString("problem")))
                c.button(R.string.reload) { home() }
                c.button(R.string.sign_in) { visit(answer.optString("signin")) }
            }
        }
        footer()
    }

    /** Where one asks for access: what the server says, else ConfigMagic's page for its own server. */
    private fun requestPage(): String {
        val told = data.optString("request")
        if (told.isNotEmpty()) return told
        val hub = prefs.getString("hub", "") ?: ""
        return if (hub.isEmpty() || Uri.parse(hub).host?.endsWith(".configmagic.com") == true) "https://acces.configmagic.com/" else ""
    }

    private fun projects(): List<JSONObject> {
        val a = data.optJSONArray("projects") ?: return emptyList()
        return (0 until a.length()).mapNotNull { a.optJSONObject(it) }.filter { it.optString("name").isNotEmpty() }
    }

    private fun openListed(p: JSONObject) {
        val name = p.optString("name")
        if (p.optString("role") == "visitor" && p.optString("visibility") != "public" && requestPage().isNotEmpty()) {
            access(name)
            return
        }
        val base = baseOf(p)
        open(Project(name, base, p.optString("role") == "administrator"))
    }

    private fun baseOf(p: JSONObject) =
        projectBase(p.optString("clone_url"), data.optString("hub").ifEmpty { DEFAULT_HUB }, p.optString("name"))

    private fun settings() {
        val c = column(getString(R.string.settings))
        buildMenu()
        val server = c.field(R.string.server_address, prefs.getString("hub", "") ?: "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        server.hint = "https://fossil.configmagic.com/"
        val updates = c.check(R.string.update_check, prefs.getBoolean("updates", true))
        c.button(R.string.save, true) {
            val typed = server.text.toString().trim()
            if (typed.isNotEmpty() && plainHttps(typed) == null) return@button say(getString(R.string.bad_address))
            prefs.edit().putString("hub", typed).putBoolean("updates", updates.isChecked).apply()
            say(getString(R.string.saved))
            home()
        }
        c.text(getString(R.string.about, version()), true).gravity = Gravity.CENTER_HORIZONTAL
    }

    // ---- the server's pages ----

    private fun pages(address: String) {
        val to = plainHttps(address) ?: return say(getString(R.string.load_failed))
        drawn++
        scroll.visibility = View.GONE
        pull.visibility = View.VISIBLE
        forgetHistory = true
        web.loadUrl(to)
    }

    /** A page of the server that belongs to no project: sign-in, new project, access. */
    private fun visit(address: String) {
        project = null
        bar.title = getString(R.string.app_name)
        bar.subtitle = null
        buildMenu()
        pages(address)
    }

    /** Read one project: its Fossil interface, with its own menu. */
    fun open(p: Project) {
        project = p
        linked = null
        bar.title = p.name
        bar.subtitle = null
        buildMenu()
        pages(p.base)
    }

    private fun page(p: Project, path: String) {
        showWeb()
        bar.subtitle = null
        web.loadUrl(p.base.trimEnd('/') + path)
    }

    private fun showWeb() {
        drawn++
        scroll.visibility = View.GONE
        pull.visibility = View.VISIBLE
    }

    /** How the administration server is reached; replaced in tests. */
    var adminApi: (String) -> AdminApi = { AdminApi(it) }

    /** ConfigMagic's administration of the open project, on Android's own screens. */
    fun administration(p: Project) {
        val server = data.optString("admin").ifEmpty { "https://admin.configmagic.com" }
        drawn++
        web.stopLoading()
        pull.visibility = View.GONE
        scroll.visibility = View.VISIBLE
        scroll.scrollTo(0, 0)
        bar.subtitle = getString(R.string.cm_admin)
        AdminScreen(this, scroll, adminApi(server), p.name) { visit("$server/") }.load()
    }

    /** The access page of the server, on Android's own screens. */
    fun access(wanted: String = "") {
        val server = requestPage().trimEnd('/')
        if (server.isEmpty()) return say(getString(R.string.adm_rqoff))
        column(getString(R.string.ask_protected))
        buildMenu()
        AccessScreen(this, scroll, adminApi(server), wanted, { visit("$server/") }, { visit(it) }).load()
    }

    // ---- menus ----

    /** EN FR RU at the top of the application's drawer, as in the desktop app's side bar. */
    private val languages: View by lazy {
        val row = MaterialButtonToggleGroup(this).apply {
            isSingleSelection = true
            isSelectionRequired = true
            val pad = (16 * resources.displayMetrics.density).toInt()
            setPadding(pad, pad, pad, pad / 2)
        }
        val now = resources.configuration.locales[0].language
        listOf("en", "fr", "ru").forEach { tag ->
            val b = MaterialButton(this, null, com.google.android.material.R.attr.materialButtonOutlinedStyle)
            b.id = View.generateViewId()
            b.text = tag.uppercase()
            row.addView(b)
            if (tag == now || (tag == "en" && now != "fr" && now != "ru")) row.check(b.id)
            b.setOnClickListener {
                drawer.closeDrawer(GravityCompat.START)
                // draws the app again, in that language
                AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(tag))
            }
        }
        row
    }

    /** With a header, the side menu leaves it to the header to keep clear of the status bar. */
    private fun fitLanguages() {
        val top = ViewCompat.getRootWindowInsets(drawer)?.getInsets(WindowInsetsCompat.Type.statusBars())?.top ?: 0
        val pad = (16 * resources.displayMetrics.density).toInt()
        if (languages.paddingTop != pad + top) languages.setPadding(pad, pad + top, pad, pad / 2)
    }

    private fun buildMenu() {
        val m = menu.menu
        m.clear()
        if (menu.headerCount > 0) menu.removeHeaderView(languages)
        val p = project
        if (p != null) {
            PAGES.forEachIndexed { i, page -> m.add(1, PAGE + i, Menu.NONE, page.first) }
            if (p.admin) {
                m.add(2, FOSSIL_ADMIN, Menu.NONE, R.string.fossil_admin)
                m.add(2, CM_ADMIN, Menu.NONE, R.string.cm_admin)
            }
            m.add(3, CLOSE, Menu.NONE, R.string.close_repo)
            return
        }
        menu.addHeaderView(languages)
        fitLanguages()
        m.add(1, HOME, Menu.NONE, R.string.home)
        val list = projects()
        if (list.isNotEmpty()) {
            val sub = m.addSubMenu(R.string.projects)
            list.forEachIndexed { i, item -> sub.add(2, PROJECT + i, Menu.NONE, item.optString("name")) }
        }
        if (data.optString("request").isNotEmpty()) m.add(3, NEW, Menu.NONE, R.string.new_project)
        if (requestPage().isNotEmpty()) m.add(3, ASK, Menu.NONE, R.string.ask_protected)
        m.add(4, SETTINGS, Menu.NONE, R.string.settings)
        if (data.optString("state") == "ok") m.add(4, SIGNOUT, Menu.NONE, R.string.sign_out)
        else if (data.optString("signin").isNotEmpty()) m.add(4, SIGNIN, Menu.NONE, R.string.sign_in)
        val sites = m.addSubMenu("ConfigMagic " + version())
        SITES.forEachIndexed { i, site -> sites.add(5, SITE + i, Menu.NONE, if (site.first == "Access") getString(R.string.access) else site.first) }
    }

    private fun chosen(id: Int) {
        val p = project
        when {
            id >= SITE -> if (SITES[id - SITE].first == "Access") access() else visit(SITES[id - SITE].second)
            id >= PROJECT -> openListed(projects()[id - PROJECT])
            p != null && id >= PAGE -> page(p, PAGES[id - PAGE].second)
            id == HOME || id == CLOSE -> home()
            id == SETTINGS -> settings()
            id == SIGNIN -> visit(data.optString("signin"))
            id == NEW -> visit(Uri.parse(data.optString("request")).buildUpon().path("nouveau").toString())
            id == ASK -> access()
            id == FOSSIL_ADMIN && p != null -> page(p, "/setup")
            id == CM_ADMIN && p != null -> administration(p)
            id == SIGNOUT -> {
                // forget the sign-in kept in this app
                CookieManager.getInstance().removeAllCookies { home() }
                CookieManager.getInstance().flush()
            }
        }
    }

    private fun say(message: String) = android.widget.Toast.makeText(this, message, android.widget.Toast.LENGTH_LONG).show()

    private fun openOutside(uri: Uri) {
        try {
            startActivity(Intent(Intent.ACTION_VIEW, uri))
        } catch (e: ActivityNotFoundException) {
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        when {
            drawer.isDrawerOpen(GravityCompat.START) -> drawer.closeDrawer(GravityCompat.START)
            pull.visibility == View.VISIBLE && web.canGoBack() -> web.goBack()
            // from the administration screens, back to the project's page
            project != null && scroll.visibility == View.VISIBLE -> { bar.subtitle = null; showWeb() }
            pull.visibility == View.VISIBLE || bar.title != getString(R.string.app_name) -> home()
            else -> super.onBackPressed()
        }
    }

    override fun onPause() {
        CookieManager.getInstance().flush() // keep the sign-in across restarts
        super.onPause()
    }

    private val PAGES get() = listOf(
        R.string.page_home to "", R.string.history to "/timeline", R.string.files to "/dir", R.string.branches to "/brlist",
        R.string.tags to "/taglist", R.string.tickets to "/reportlist", R.string.wiki to "/wcontent", R.string.forum to "/forum",
    )

    private companion object {
        const val HOME = 1
        const val CLOSE = 2
        const val SETTINGS = 3
        const val SIGNIN = 4
        const val SIGNOUT = 5
        const val NEW = 6
        const val ASK = 7
        const val FOSSIL_ADMIN = 8
        const val CM_ADMIN = 9
        const val PAGE = 100
        const val PROJECT = 1000
        const val SITE = 100000
        const val DEFAULT_HUB = "https://fossil.configmagic.com/"
        const val RELEASES = "https://github.com/chris2fr/configmagic/releases/latest"
        val SITES = listOf(
            "www" to "https://www.configmagic.com/",
            "Fossil" to "https://fossil.configmagic.com/",
            "Admin" to "https://admin.configmagic.com/",
            "Access" to "https://acces.configmagic.com/",
            "resdigita.org" to "https://resdigita.org/",
        )
    }
}

/** latest is a higher x.y.z than current. */
fun isNewer(latest: String, current: String): Boolean {
    fun parts(v: String) = v.removePrefix("v").split('.', '-').take(3).map { it.toIntOrNull() }
    val a = parts(latest)
    val b = parts(current)
    if (a.size < 3 || b.size < 3 || null in a || null in b) return false
    val i = (0..2).firstOrNull { a[it] != b[it] } ?: return false
    return a[i]!! > b[i]!!
}
