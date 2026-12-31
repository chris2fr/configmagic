package com.configmagic.app

import android.print.PrintManager
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.os.SystemClock
import android.os.Looper
import android.os.Handler
import android.provider.OpenableColumns
import android.text.InputType
import android.view.Gravity
import android.view.Menu
import android.view.MenuItem
import android.view.View
import android.webkit.CookieManager
import android.webkit.MimeTypeMap
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.appcompat.app.AppCompatDelegate
import androidx.core.content.FileProvider
import androidx.core.os.LocaleListCompat
import androidx.core.view.GravityCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.drawerlayout.widget.DrawerLayout
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import com.google.android.material.floatingactionbutton.FloatingActionButton
import com.google.android.material.appbar.MaterialToolbar
import android.view.KeyEvent
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import com.google.android.material.button.MaterialButton
import com.google.android.material.navigation.NavigationView
import java.io.File
import java.io.IOException
import kotlin.concurrent.thread
import org.json.JSONObject

/**
 * Configmagic on Android: nothing is copied to the phone, and after sign-in nothing is a web
 * page. The list of projects, a repository's history, files, tickets, wiki and forum, its
 * administration and the access requests are Android screens, fed by the server's API.
 */
/** The Hub's own project, as the server names it. */
private const val HUB_PROJECT = "hub"

class MainActivity : AppCompatActivity() {

    private lateinit var drawer: DrawerLayout
    private lateinit var bar: MaterialToolbar
    private lateinit var menu: NavigationView
    private lateinit var scroll: ScrollView
    private lateinit var pull: SwipeRefreshLayout
    private lateinit var talk: FloatingActionButton
    private var hubTalk = false // the opening screen, signed in: the Hub's chat floats there
    private lateinit var web: WebView

    /** The repository that is open, or null on the app's own screens. */
    private var repo: RepoScreen? = null
    private var admin = false
    /** How the server's API is reached; replaced in tests. */
    var adminApi: (String) -> AdminApi = { AdminApi(it) }
    private var can = JSONObject()
    private var signingIn: (() -> Unit)? = null
    private var data = JSONObject()
    private var newer = ""
    private var linked: String? = null
    private var drawn = 0

    private val prefs by lazy { getSharedPreferences("configmagic", Context.MODE_PRIVATE) }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        Times.zone = prefs.getString("zone", null) ?: Times.DEFAULT
        prefs.getString("hub", null)?.let { if (ServerApi.today(it) != it) prefs.edit().putString("hub", ServerApi.today(it)).apply() }
        setContentView(R.layout.main)
        drawer = findViewById(R.id.drawer)
        bar = findViewById(R.id.bar)
        menu = findViewById(R.id.menu)
        scroll = findViewById(R.id.scroll)
        pull = findViewById(R.id.pull)
        talk = findViewById(R.id.chat)
        talk.setOnClickListener { if (repo == null) openHub(Page.Chat) else repo?.open(Page.Chat) }
        web = findViewById(R.id.web)
        bar.setNavigationOnClickListener { drawer.openDrawer(GravityCompat.START) }
        menu.setNavigationItemSelectedListener { item ->
            drawer.closeDrawer(GravityCompat.START)
            chosen(item.itemId)
            true
        }
        browser()
        pull.setOnRefreshListener { refresh?.invoke() ?: run { pull.isRefreshing = false } }
        linked = link(intent)
        home()
    }

    // a new version is looked for on coming to the front, and every few hours while open
    private val ticker = Handler(Looper.getMainLooper())
    private var looked = 0L
    private val lookAgain = object : Runnable {
        override fun run() {
            val due = looked == 0L || SystemClock.elapsedRealtime() - looked >= LOOK_EVERY
            if (due && prefs.getBoolean("updates", true)) {
                looked = SystemClock.elapsedRealtime()
                checkVersion()
            }
            ticker.postDelayed(this, LOOK_EVERY)
        }
    }

    override fun onResume() {
        super.onResume()
        ticker.removeCallbacks(lookAgain)
        ticker.post(lookAgain)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        link(intent)?.let { linked = it; home() }
    }

    private fun link(from: Intent?): String? = from?.dataString?.let { appLinkAddress(it) }

    /** The web view signs in and nothing else: it closes as soon as the server knows the person. */
    private fun browser() {
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = true
        web.settings.allowFileAccess = false
        web.settings.allowContentAccess = false
        CookieManager.getInstance().setAcceptCookie(true)
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, true) // single sign-on
        web.webViewClient = object : WebViewClient() {
            // https only; nothing else is ever loaded
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest) = request.url.scheme != "https"

            override fun onPageFinished(view: WebView, url: String) {
                signedIn()
            }

            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame) say(getString(R.string.load_failed) + " " + request.url.host)
            }
        }
    }

    private var probe: Pair<String, String>? = null

    /** Shows the sign-in of server; once whoami answers, the app's screen takes over again. */
    private fun signIn(server: String, whoami: String = "/api/whoami", then: () -> Unit) {
        val to = plainHttps(server.trimEnd('/') + "/") ?: return say(getString(R.string.load_failed))
        probe = server.trimEnd('/') to whoami
        signingIn = then
        pull.visibility = View.GONE
        talk.visibility = View.GONE
        web.visibility = View.VISIBLE
        bar.title = getString(R.string.sign_in)
        bar.subtitle = null
        web.loadUrl(to)
    }

    private fun signedIn() {
        val (server, whoami) = probe ?: return
        if (signingIn == null) return
        thread {
            val known = try {
                adminApi(server).get(whoami)
                true
            } catch (e: java.io.IOException) {
                false
            }
            if (known) runOnUiThread {
                val then = signingIn ?: return@runOnUiThread
                closeSignIn()
                then()
            }
        }
    }

    /** Asks GitHub now, whatever the setting for looking at start says. */
    private fun lookForUpdate() {
        val current = version()
        thread {
            val latest = ServerApi.latest(current).optString("latest")
            runOnUiThread {
                when {
                    latest.isEmpty() -> say(getString(R.string.update_unreachable))
                    isNewer(latest, current) -> { newer = latest; update(latest) }
                    else -> say(getString(R.string.update_none, current))
                }
            }
        }
    }

    private var updating = false

    /** Downloads the new version and hands it to Android, which asks before installing. */
    private fun update(tag: String) {
        if (updating) return
        updating = true
        say(getString(R.string.update_downloading, tag))
        thread {
            var file: File? = null
            var problem = ""
            try {
                file = Update.fetch(tag, File(cacheDir, "files/update"))
            } catch (e: IOException) {
                problem = e.message.orEmpty()
            }
            val same = file?.let { Update.sameSigner(this, it) } ?: true
            runOnUiThread {
                updating = false
                val ready = file
                when {
                    ready == null -> say(getString(R.string.adm_failed, problem))
                    !same -> MaterialAlertDialogBuilder(this).setMessage(R.string.update_otherkey)
                        .setPositiveButton(R.string.update_page) { _, _ -> openOutside(Uri.parse(RELEASES)) }
                        .setNegativeButton(android.R.string.cancel, null).show()
                    else -> try {
                        startActivity(
                            Intent(Intent.ACTION_VIEW)
                                .setDataAndType(FileProvider.getUriForFile(this, "$packageName.files", ready), "application/vnd.android.package-archive")
                                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION),
                        )
                    } catch (e: ActivityNotFoundException) {
                        openOutside(Uri.parse(RELEASES))
                    }
                }
            }
        }
    }

    private fun closeSignIn() {
        signingIn = null
        probe = null
        web.stopLoading()
        web.visibility = View.GONE
        pull.visibility = View.VISIBLE
        CookieManager.getInstance().flush()
        floatingChat()
    }

    private fun version() = packageManager.getPackageInfo(packageName, 0).versionName ?: ""

    private fun checkVersion() {
        val current = version()
        thread {
            val latest = ServerApi.latest(current).optString("latest")
            if (isNewer(latest, current)) runOnUiThread {
                val first = latest != newer
                newer = latest
                if (repo == null && signingIn == null && bar.title == getString(R.string.app_name)) draw(data)
                // away from the opening screen, it is said once; the button waits there
                else if (first) say(getString(R.string.newer_menu, latest))
            }
        }
    }

    // ---- the app's own screens ----

    /** The one floating chat: the project's on its screens, the Hub's (teal) on the opening one. */
    private fun floatingChat() {
        val open = repo
        val shown = if (open == null) hubTalk else can.optBoolean("chat") && !administering && open.page != Page.Chat
        val name = getString(if (open == null || open.project == HUB_PROJECT) R.string.hub_chat else R.string.chat)
        val colour = if (open == null || open.project == HUB_PROJECT) 0xFF0E6F68.toInt() else getColor(R.color.accent)
        talk.backgroundTintList = android.content.res.ColorStateList.valueOf(colour)
        talk.contentDescription = name
        talk.tooltipText = name
        talk.visibility = if (shown && signingIn == null) View.VISIBLE else View.GONE
    }

    private fun column(title: String): Column {
        if (signingIn != null) closeSignIn()
        repo = null
        administering = false
        hubTalk = false
        talk.visibility = View.GONE
        drawn++
        pull.isRefreshing = false
        bar.title = title
        bar.subtitle = null
        bar.menu.clear()
        scroll.removeAllViews()
        refresh = null
        return Column(this).also { scroll.addView(it) }
    }

    /** What pulling down does on the screen shown. */
    private var refresh: (() -> Unit)? = null

    /** The opening screen: the list is asked of the server again each time. */
    fun home() {
        draw(JSONObject().put("state", "loading"))
        val mine = drawn
        val hub = prefs.getString("hub", "") ?: ""
        thread {
            val answer = ServerApi.projects(hub)
            runOnUiThread {
                if (mine != drawn) return@runOnUiThread
                draw(answer)
                if (answer.optString("state") == "ok") syncZone(answer.optString("admin"))
            }
        }
    }

    /** The opening screen for an answer of the server (ServerApi.projects). */
    fun draw(answer: JSONObject) {
        data = answer
        val c = column(getString(R.string.app_name))
        refresh = { home() }
        buildMenu()
        icons(answer)
        if (newer.isNotEmpty()) c.button(getString(R.string.newer, newer)) { update(newer) }
        c.splash()
        val footer = { c.text("Configmagic " + version(), true).gravity = Gravity.CENTER_HORIZONTAL }
        linked?.let { address ->
            c.title(getString(R.string.linked))
            c.text(address, true)
            val listed = projects().firstOrNull { baseOf(it).trimEnd('/') == address.trimEnd('/') }
            if (listed != null) c.button(R.string.open, true) { openListed(listed) }
            else if (answer.optString("state") == "ok") c.text(getString(R.string.not_listed))
            Unit
        }
        val state = answer.optString("state")
        if (state == "ok") recent(c)
        if (state == "signin") c.button(getString(R.string.log_in_hub), true) { logIn() }.apply {
            textSize = 22f
            minHeight = (72 * resources.displayMetrics.density).toInt()
        }
        val hub = hubHost(answer)
        c.text(getString(R.string.hub_line, hub)).apply {
            gravity = Gravity.CENTER_HORIZONTAL
            setTextIsSelectable(false)
            setOnClickListener { settings() }
        }
        when (state) {
            "loading" -> c.text(getString(R.string.loading))
            "signin", "ok" -> panes(c, answer)
            else -> {
                c.text(getString(R.string.problem, answer.optString("problem")))
                c.button(R.string.reload) { home() }
                c.button(R.string.sign_in) { logIn() }
            }
        }
        // the Hub's own project, on the app's screens: its chat in sight, the rest behind one button
        if (state == "ok" && hub.isNotEmpty()) {
            hubTalk = true
            floatingChat()
            c.button(R.string.hub_more) {
                val names = arrayOf(getString(R.string.hub_wiki), getString(R.string.hub_tickets), getString(R.string.hub_forum))
                MaterialAlertDialogBuilder(this).setTitle(R.string.hub_more)
                    .setItems(names) { _, i -> openHub(listOf(Page.Wiki, Page.Tickets, Page.Forum)[i]) }.show()
            }
        }
        footer()
    }

    private fun logIn() = signIn(adminServer()) { home() }

    /** The host of the Hub the opening screen shows. */
    private fun hubHost(answer: JSONObject) =
        Uri.parse(answer.optString("hub").ifEmpty { prefs.getString("hub", "").orEmpty().ifEmpty { DEFAULT_HUB } }).host.orEmpty()

    /** Chat, language, settings and account at the top right of the opening screen, as in the desktop app. */
    private fun icons(answer: JSONObject) {
        bar.menu.clear()
        helpButton(R.drawable.animal_bug)
        bar.menu.add(R.string.language).setIcon(R.drawable.ic_language).apply { setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS) }
            .setOnMenuItemClickListener { chooseLanguage(); true }
        bar.menu.add(R.string.settings).setIcon(R.drawable.ic_settings).apply { setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS) }
            .setOnMenuItemClickListener { settings(); true }
        bar.menu.add(R.string.account).setIcon(R.drawable.ic_person).apply { setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS) }
            .setOnMenuItemClickListener {
                if (answer.optString("state") != "ok") logIn()
                else MaterialAlertDialogBuilder(this).setMessage(getString(R.string.signed_as, answer.optString("who")))
                    .setPositiveButton(android.R.string.ok, null).setNegativeButton(R.string.sign_out) { _, _ -> signOut() }
                    .setNeutralButton(R.string.time_zone) { _, _ -> chooseZone() }.show()
                true
            }
    }

    /** The zone chosen on another device, as the Hub keeps it; a choice made here that never
     *  reached it is sent first. A Hub that keeps none leaves this phone's. */
    private fun syncZone(admin: String) {
        if (admin.isEmpty()) return
        val api = adminApi(admin)
        val mine = prefs.getString("zone", null)
        val unsent = prefs.getBoolean("zoneUnsent", false)
        Thread {
            try {
                val theirs = api.get("/api/me/settings").optJSONObject("settings")?.optString("timezone").orEmpty()
                if (mine != null && (unsent || theirs.isEmpty())) sendZone(api, mine)
                else if (theirs.isNotEmpty() && theirs != Times.zone) runOnUiThread {
                    Times.zone = theirs
                    prefs.edit().putString("zone", theirs).apply()
                    home()
                }
            } catch (e: java.io.IOException) {
                // not signed in there, or an older server: this phone's zone stays
            }
        }.start()
    }

    private fun sendZone(api: AdminApi, zone: String) {
        api.post("/api/me/settings", JSONObject().put("name", "timezone").put("value", zone))
        prefs.edit().putBoolean("zoneUnsent", false).apply()
    }

    /** The zone the times are shown in, kept on this phone and by the Hub. */
    private fun chooseZone() {
        val zones = Times.zones()
        MaterialAlertDialogBuilder(this).setTitle(R.string.time_zone)
            .setSingleChoiceItems(zones.toTypedArray(), zones.indexOf(Times.zone)) { dialog, i ->
                Times.zone = zones[i]
                prefs.edit().putString("zone", zones[i]).putBoolean("zoneUnsent", true).apply()
                val admin = data.optString("admin")
                if (admin.isNotEmpty()) adminApi(admin).let { api -> Thread { try { sendZone(api, zones[i]) } catch (e: java.io.IOException) { } }.start() }
                dialog.dismiss()
                home()
            }.setNegativeButton(android.R.string.cancel, null).show()
    }

    /** Forget the sign-in kept in this app. */
    private fun signOut() {
        CookieManager.getInstance().removeAllCookies { home() }
        CookieManager.getInstance().flush()
    }

    /** Which of the Hub's panes is open: "public", "protected" or "private". */
    private var pane = "public"

    private fun all(key: String): List<JSONObject> {
        val a = data.optJSONArray(key) ?: return emptyList()
        return (0 until a.length()).mapNotNull { a.optJSONObject(it) }.filter { it.optString("name").isNotEmpty() }
    }

    /** The Hub's projects in index cards: Public, Group and Private once signed in, else what anyone may read. */
    private fun panes(c: Column, answer: JSONObject) {
        val signed = answer.optString("state") == "ok"
        val kinds = if (signed) listOf("public", "protected", "private") else listOf("public")
        // "My projects", above the tabs: those on whose team you are, the private ones first
        val groups = listOf("private", "shared", "protected", "team", "public")
        val own = if (signed) projects().filter { it.optString("mine").isNotEmpty() }.sortedBy { groups.indexOf(it.optString("mine")) } else emptyList()
        if (own.isNotEmpty()) {
            c.title(getString(R.string.my_projects))
            own.forEach { p -> c.file(c.row(p.optString("name"), p.optString("description")) { openListed(p) }, p, p.optString("visibility")) }
        }
        if (pane !in kinds) pane = "public"
        val labels = mapOf("public" to R.string.adm_vispub, "protected" to R.string.tab_group, "private" to R.string.adm_vispriv)
        val card = c.cards(kinds.map { getString(labels.getValue(it)) }, kinds.indexOf(pane), folders = true) { pane = kinds[it]; draw(data) }
        // a server that does not say how a project is open: only its own people see it here
        val list = if (signed) projects().filter { it.optString("visibility").ifEmpty { "private" } == pane } else all("public")
        if (!signed && data.isNull("public")) card.button(R.string.public_web) {
            openOutside(Uri.parse("https://" + Uri.parse(data.optString("hub")).authority + "/public/"))
        }
        else if (list.isEmpty()) card.text(getString(R.string.empty))
        list.forEachIndexed { i, p ->
            val visitor = signed && p.optString("role") == "visitor" && p.optString("visibility") != "public"
            val about = listOf(if (visitor) getString(R.string.request_access) else "", p.optString("description")).filter { it.isNotEmpty() }.joinToString(" · ")
            val line = card.row(p.optString("name"), about) { if (signed) openListed(p) else open(p.optString("name"), false) }
            card.file(line, p, p.optString("visibility").ifEmpty { pane })
            card.striped(line, i)
        }
        if (signed && pane != "public" && data.optString("request").isNotEmpty()) card.button(R.string.ask_new) { newProject() }
        card.button(R.string.reload) { home() }
    }

    /** A new project is asked for here, in the app. */
    private fun newProject() {
        val server = requestPage().trimEnd('/')
        if (server.isEmpty()) return say(getString(R.string.adm_rqoff))
        column(getString(R.string.new_project))
        buildMenu()
        val screen = AccessScreen(
            this, scroll, adminApi(server), "",
            { signIn(server, "/api/request/who") { newProject() } },
            { openOutside(Uri.parse(it)) },
            true,
        )
        refresh = { pull.isRefreshing = false; screen.load("") }
        screen.load()
    }

    /** Up to six projects opened lately, those the server still offers. */
    private fun recent(c: Column) {
        if (data.optString("state") != "ok") return
        val here = projects().associateBy { it.optString("name") }
        val names = prefs.getString("recent", "").orEmpty().split("\n").filter { it in here }
        if (names.isEmpty()) return
        c.title(getString(R.string.recent))
        c.chips(names, drop = { forget(names[it]) }) { openListed(here.getValue(names[it])) }
        c.button(R.string.recent_clear) { forget(null) }
    }

    /** Takes one project off the recent list, or all of them; the projects stay as they are. */
    private fun forget(name: String?) {
        val left = if (name == null) emptyList() else prefs.getString("recent", "").orEmpty().split("\n").filter { it.isNotEmpty() && it != name }
        prefs.edit().putString("recent", left.joinToString("\n")).apply()
        draw(data)
    }

    private fun remember(name: String) {
        val before = prefs.getString("recent", "").orEmpty().split("\n").filter { it.isNotEmpty() && it != name }
        prefs.edit().putString("recent", (listOf(name) + before).take(6).joinToString("\n")).apply()
    }

    /** A project's name, with who may read it as the Hub says. */
    private fun named(name: String): String {
        if (name == HUB_PROJECT) return "Configmagic Hub"
        val short = "Cm: " + name.substringAfterLast('/')
        val word = when (projects().firstOrNull { it.optString("name") == name }?.optString("visibility")) {
            "public" -> R.string.adm_vispub
            "protected" -> R.string.tab_group
            "private" -> R.string.adm_vispriv
            else -> return short
        }
        return "$short · ${getString(word)}"
    }

    /** The icon of who may read a project: a lock, two people or a globe. */
    private fun accessIcon(name: String): Pair<Int, Int>? =
        when (projects().firstOrNull { it.optString("name") == name }?.optString("visibility")) {
            "public" -> R.drawable.ic_public to R.string.adm_vispub
            "protected" -> R.drawable.ic_protected to R.string.tab_group
            "private" -> R.drawable.ic_private to R.string.adm_vispriv
            else -> null
        }

    /** Where one asks for access: what the server says, else Configmagic's page for its own server. */
    private fun requestPage(): String {
        val told = data.optString("request")
        if (told.isNotEmpty()) return told
        val hub = prefs.getString("hub", "") ?: ""
        return if (hub.isEmpty() || Uri.parse(hub).host?.let { it == "configmagic.com" || it.endsWith(".configmagic.com") } == true) "https://configmagic.com/admin/permissions" else ""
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
        open(name, p.optString("role") == "administrator")
    }

    /** Fossil's own web interface of a project, in the phone's browser. */
    private fun openFossil(name: String) = openOutside(Uri.parse(fossilBase(name)))

    /** The project's page in the Hub's web app, in the phone's browser. */
    private fun openWebapp(name: String) = openOutside(
        Uri.parse(if (name == HUB_PROJECT) "https://" + hubHost(data) + "/hub/" else fossilBase(name).replaceFirst("/f/", "/p/")),
    )

    private fun fossilBase(name: String) =
        if (name == HUB_PROJECT) "https://" + hubHost(data) + "/hub/fossil" else baseOf((projects() + all("public")).firstOrNull { it.optString("name") == name } ?: JSONObject().put("name", name))

    /** Kept until the printer has its pages: a WebView nobody holds may be thrown away. */
    private var paper: WebView? = null

    /** What is on the screen, to a printer or a PDF file, by the phone's own print window. */
    private fun printScreen() {
        val screen = repo ?: return
        val title = screen.project + " · " + screen.pageTitle()
        val html = printable(title, screen.pieces())
        paper = WebView(this).apply {
            webViewClient = object : WebViewClient() {
                override fun onPageFinished(view: WebView, url: String) {
                    val printer = getSystemService(Context.PRINT_SERVICE) as PrintManager
                    printer.print(title, view.createPrintDocumentAdapter(title), null)
                }
            }
            loadDataWithBaseURL(null, html, "text/html", "utf-8", null)
        }
    }

    /** The address of what is on the screen, to another application: it opens for those who may read the project. */
    private fun shareScreen(name: String) {
        val screen = repo ?: return
        val send = Intent(Intent.ACTION_SEND).setType("text/plain")
            .putExtra(Intent.EXTRA_SUBJECT, name + " · " + screen.pageTitle())
            .putExtra(Intent.EXTRA_TEXT, pageAddress(fossilBase(name), screen.page))
        startActivity(Intent.createChooser(send, getString(R.string.share)))
    }

    private fun adminServer() = data.optString("admin").ifEmpty { "https://configmagic.com/admin" }

    /** A view of the Hub's own project, in the app like any project's. */
    private fun openHub(page: Page) {
        open(HUB_PROJECT, false)
        repo?.open(page)
    }

    /** Open one repository, on its home screen, with its own menu. */
    fun open(name: String, administrator: Boolean) {
        column(named(name))
        // the Hub's own project is not among one's projects
        if (name != HUB_PROJECT) remember(name)
        linked = null
        admin = administrator
        can = JSONObject()
        val screen = RepoScreen(
            this, scroll, adminApi(adminServer()), name, adminServer(),
            signIn = { signIn(adminServer()) { repo?.show() } },
            view = { hand(it, false) },
            rights = { can = it; buildMenu(); gear(name); floatingChat() },
            heading = { bar.title = named(name); bar.subtitle = it; floatingChat() },
            done = { pull.isRefreshing = false },
            hand = ::hand,
            choose = { then -> chosen = then; pickFile.launch(arrayOf("*/*")) },
            photo = ::takePhoto,
            print = ::printScreen,
            share = { shareScreen(name) },
            fossil = { openFossil(name) },
            site = { fossilBase(name) },
            access = accessIcon(name),
        )
        repo = screen
        refresh = { screen.show() }
        buildMenu()
        gear(name)
        screen.show()
    }

    /** The page F1 and the "?" open: that of the animal of the screen. */
    private var helpPicture = R.drawable.animal_bug

    private fun helpButton(picture: Int) {
        helpPicture = picture
        bar.menu.add(R.string.help).setIcon(R.drawable.ic_help).apply { setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS) }
            .setOnMenuItemClickListener { help(this, picture); true }
    }

    override fun onKeyDown(keyCode: Int, event: KeyEvent): Boolean {
        if (keyCode != KeyEvent.KEYCODE_F1) return super.onKeyDown(keyCode, event)
        help(this, helpPicture)
        return true
    }

    /** "Fossil UI" with Fossil's logo before it: a pop-up menu shows no icons of its own. */
    private fun withFossil(): CharSequence {
        val words = android.text.SpannableString("\u2003\u2002" + getString(R.string.open_fossil))
        val logo = getDrawable(R.drawable.fossil_logo) ?: return getString(R.string.open_fossil)
        val side = (22 * resources.displayMetrics.density).toInt()
        logo.setBounds(0, 0, side, side)
        words.setSpan(android.text.style.ImageSpan(logo), 0, 1, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        return words
    }

    /** "Open in Webapp" with the cat marked "web" before it, as [withFossil] does for Fossil's logo. */
    private fun withCatWeb(): CharSequence {
        val words = android.text.SpannableString("\u2003\u2002" + getString(R.string.open_webapp))
        val logo = getDrawable(R.drawable.cat_web) ?: return getString(R.string.open_webapp)
        val side = (24 * resources.displayMetrics.density).toInt()
        logo.setBounds(0, 0, side, side)
        words.setSpan(android.text.style.ImageSpan(logo), 0, 1, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        return words
    }

    private fun gear(name: String) {
        bar.menu.clear()
        helpButton(R.drawable.animal_cat)
        val sub = bar.menu.addSubMenu(R.string.settings)
        sub.item.setIcon(R.drawable.ic_settings).setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS)
        if (admin) sub.add(R.string.cm_admin).setOnMenuItemClickListener { administration(name); true }
        sub.add(withFossil()).setOnMenuItemClickListener { openFossil(name); true }
        sub.add(withCatWeb()).setOnMenuItemClickListener { openWebapp(name); true }
        sub.add(R.string.print).setOnMenuItemClickListener { printScreen(); true }
        sub.add(R.string.share).setOnMenuItemClickListener { shareScreen(name); true }
        sub.add(R.string.language).setOnMenuItemClickListener { chooseLanguage(); true }
        bar.menu.add(R.string.close_repo).setIcon(R.drawable.ic_close).apply { setShowAsAction(MenuItem.SHOW_AS_ACTION_ALWAYS) }
            .setOnMenuItemClickListener { closeProject(); true }
    }

    /** Leaving a project takes two taps: the cross (or back), then yes. */
    private fun closeProject() {
        val name = repo?.project?.substringAfterLast('/') ?: return home()
        if (repo?.project == HUB_PROJECT) return home() // nothing to leave: these are the Hub's own views
        MaterialAlertDialogBuilder(this).setMessage(getString(R.string.close_ask, name))
            .setPositiveButton(R.string.close_repo) { _, _ -> home() }.setNegativeButton(android.R.string.cancel, null).show()
    }

    private fun baseOf(p: JSONObject) =
        projectBase(p.optString("clone_url"), data.optString("hub").ifEmpty { DEFAULT_HUB }, p.optString("name"))

    private fun settings() {
        val c = column(getString(R.string.settings))
        buildMenu()
        val server = c.field(R.string.server_address, prefs.getString("hub", "").orEmpty().ifEmpty { DEFAULT_HUB }, InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        val updates = c.check(R.string.update_check, prefs.getBoolean("updates", true))
        val keepass = c.check(R.string.vault_setting, vaults())
        c.button(R.string.save, true) {
            val typed = server.text.toString().trim()
            if (typed.isNotEmpty() && plainHttps(typed) == null) return@button say(getString(R.string.bad_address))
            // the usual address is not kept, so that it stays the usual one
            prefs.edit().putString("hub", if (typed == DEFAULT_HUB) "" else typed).putBoolean("updates", updates.isChecked).apply()
            prefs.edit().putBoolean("vaults", keepass.isChecked).apply()
            say(getString(R.string.saved))
            home()
        }
        c.button(R.string.update_now) { lookForUpdate() }
        c.button(R.string.back_home) { home() }
        c.text(getString(R.string.about, version()), true).gravity = Gravity.CENTER_HORIZONTAL
    }

    /** The access page of the server, on Android's own screens. */
    fun access(wanted: String = "") {
        val server = requestPage().trimEnd('/')
        if (server.isEmpty()) return say(getString(R.string.adm_rqoff))
        column(getString(R.string.ask_protected))
        buildMenu()
        val screen = AccessScreen(
            this, scroll, adminApi(server), wanted,
            { signIn(server, "/api/request/who") { access(wanted) } },
            { openOutside(Uri.parse(it)) },
        )
        refresh = { pull.isRefreshing = false; screen.load("") }
        screen.load()
    }

    // ---- menus ----

    /** The languages by their own names, the one in use marked. */
    private fun chooseLanguage() {
        val tags = arrayOf("en", "fr", "ru", "es", "ar")
        val now = tags.indexOf(resources.configuration.locales[0].language).coerceAtLeast(0)
        MaterialAlertDialogBuilder(this).setTitle(R.string.language)
            .setSingleChoiceItems(arrayOf("English", "Français", "Русский", "Español", "العربية"), now) { dialog, i ->
                dialog.dismiss()
                // draws the app again, in that language
                AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(tags[i]))
            }.show()
    }

    /** At the top of a repository's menu: an arrow in a circle that closes it, back to Configmagic. */
    private fun closer(): View {
        val d = resources.displayMetrics.density
        fun dp(n: Int) = (n * d).toInt()
        val top = ViewCompat.getRootWindowInsets(drawer)?.getInsets(WindowInsetsCompat.Type.statusBars())?.top ?: 0
        return LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(16), dp(16) + top, dp(16), dp(8))
            addView(
                MaterialButton(context, null, com.google.android.material.R.attr.materialIconButtonOutlinedStyle).apply {
                    setIconResource(R.drawable.ic_back)
                    contentDescription = getString(R.string.close_repo)
                    setOnClickListener {
                        drawer.closeDrawer(GravityCompat.START)
                        closeProject()
                    }
                },
                LinearLayout.LayoutParams(dp(48), dp(48)),
            )
            // where the arrow leads; the project's own name heads the menu below
            addView(TextView(context).apply {
                text = getString(R.string.app_name)
                setPadding(dp(16), 0, 0, 0)
                setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_TitleMedium)
            })
        }
    }

    private var closing: View? = null

    /** The sites of the Hub in use. */
    private fun sites(): List<Pair<String, String>> {
        val chosen = data.optString("hub").ifEmpty { prefs.getString("hub", "").orEmpty().ifEmpty { DEFAULT_HUB } }
        val hub = "https://" + (Uri.parse(chosen).authority ?: "configmagic.com")
        return listOf("Configmagic" to "$hub/www/", "Hub" to "$hub/hub/", "Hub Admin" to "$hub/hub/admin/", "Resdigita" to "https://resdigita.com/")
    }

    private fun buildMenu() {
        val m = menu.menu
        m.clear()
        menu.itemIconTintList = null // Fossil's logo keeps its own colour
        if (menu.headerCount > 0) menu.removeHeaderView(menu.getHeaderView(0))
        val open = repo
        if (open != null) {
            val name = open.project.substringAfterLast('/')
            closing = closer().also { menu.addHeaderView(it) }
            fun section(id: Int, title: Int, icon: Int, right: String? = null) {
                if (right == null || can.optBoolean(right, true)) m.add(1, id, Menu.NONE, title).setIcon(icon)
            }
            m.add(1, PAGE + 0, Menu.NONE, name).setIcon(R.drawable.ic_folder) // the project's home, by its name
            // the order of the desktop app's buttons
            section(PAGE + 5, R.string.tickets, R.drawable.ic_sec_tickets, "tickets")
            section(PAGE + 6, R.string.wiki, R.drawable.ic_sec_wiki, "wiki")
            section(PAGE + 7, R.string.forum, R.drawable.ic_sec_forum, "forum")
            section(PAGE + 9, R.string.downloads, R.drawable.ic_sec_downloads, "files")
            section(PAGE + 2, R.string.versioned_files, R.drawable.ic_sec_files, "files")
            section(PAGE + 1, R.string.history, R.drawable.ic_sec_history)
            section(PAGE + 3, R.string.branches, R.drawable.ic_sec_branches, "files")
            section(PAGE + 4, R.string.tags, R.drawable.ic_sec_tags, "files")
            m.add(1, PAGE + 10, Menu.NONE, R.string.search_project).setIcon(R.drawable.ic_search)
            m.add(2, FOSSIL_UI, Menu.NONE, R.string.open_fossil).setIcon(R.drawable.fossil_logo)
            m.add(2, WEBAPP, Menu.NONE, R.string.open_webapp).setIcon(R.drawable.cat_web)
            if (admin) m.add(2, CM_ADMIN, Menu.NONE, R.string.cm_admin).setIcon(R.drawable.ic_settings)
            if (vaults()) m.add(2, MYVAULT, Menu.NONE, R.string.my_vault).setIcon(R.drawable.ic_protected)
            return
        }
        m.add(1, HOME, Menu.NONE, R.string.home).setIcon(R.drawable.ic_folder)
        val list = projects()
        if (list.isNotEmpty()) {
            val sub = m.addSubMenu(R.string.projects)
            list.forEachIndexed { i, item -> sub.add(2, PROJECT + i, Menu.NONE, item.optString("name")) }
        }
        if (data.optString("request").isNotEmpty()) m.add(3, NEW, Menu.NONE, R.string.new_project).setIcon(R.drawable.ic_add)
        if (requestPage().isNotEmpty()) m.add(3, ASK, Menu.NONE, R.string.ask_protected).setIcon(R.drawable.ic_protected)
        if (vaults()) m.add(4, MYVAULT, Menu.NONE, R.string.my_vault).setIcon(R.drawable.ic_protected)
        m.add(4, SETTINGS, Menu.NONE, R.string.settings).setIcon(R.drawable.ic_settings)
        if (data.optString("state") == "ok") m.add(4, SIGNOUT, Menu.NONE, R.string.sign_out).setIcon(R.drawable.ic_person)
        else if (data.optString("signin").isNotEmpty()) m.add(4, SIGNIN, Menu.NONE, R.string.sign_in).setIcon(R.drawable.ic_person)
        val sites = m.addSubMenu("Configmagic " + version())
        sites().forEachIndexed { i, site -> sites.add(5, SITE + i, Menu.NONE, if (site.first == "Access") getString(R.string.access) else site.first) }
    }

    private fun chosen(id: Int) {
        when {
            // the websites are websites: they open in the phone's browser
            id >= SITE -> if (sites()[id - SITE].first == "Access") access() else if (sites()[id - SITE].first == "Hub") home() else openOutside(Uri.parse(sites()[id - SITE].second))
            id >= PROJECT -> openListed(projects()[id - PROJECT])
            id >= PAGE -> repo?.let {
                if (signingIn != null) closeSignIn()
                pull.visibility = View.VISIBLE
                administering = false
                refresh = { it.show() }
                it.open(SECTIONS[id - PAGE])
            }
            id == HOME -> home()
            id == SETTINGS -> settings()
            id == MYVAULT -> myVault()
            id == SIGNIN -> signIn(adminServer()) { home() }
            id == NEW -> newProject()
            id == ASK -> access()
            id == FOSSIL_UI -> repo?.let { openFossil(it.project) }
            id == WEBAPP -> repo?.let { openWebapp(it.project) }
            id == CM_ADMIN -> repo?.let { administration(it.project) }
            id == SIGNOUT -> {
                signOut()
            }
        }
    }

    /** Configmagic's administration of the open repository; "back" returns to it. */
    fun administration(name: String) {
        val open = repo ?: return
        val server = adminServer()
        drawn++
        scroll.scrollTo(0, 0)
        bar.subtitle = getString(R.string.cm_admin)
        administering = true
        val screen = AdminScreen(this, scroll, adminApi(server), name) { signIn(server) { administration(open.project) } }
        refresh = { pull.isRefreshing = false; screen.load() }
        screen.load()
    }

    private var administering = false

    /** The downloaded file waiting for the person to choose where to save it. */
    private var saving: File? = null

    private val saveAs = registerForActivityResult(ActivityResultContracts.CreateDocument("application/octet-stream")) { to ->
        val from = saving
        saving = null
        if (to == null || from == null) return@registerForActivityResult
        thread {
            val done = try {
                contentResolver.openOutputStream(to)?.use { out -> from.inputStream().use { it.copyTo(out) } } != null
            } catch (e: IOException) {
                false
            }
            runOnUiThread { say(if (done) getString(R.string.file_saved) else getString(R.string.adm_failed, from.name)) }
        }
    }

    /** A downloaded file goes to the phone's viewer for its kind; with none, or on request, it is saved. */
    private fun hand(file: File, save: Boolean) {
        if (!save) {
            val kind = MimeTypeMap.getSingleton().getMimeTypeFromExtension(file.extension.lowercase()) ?: "application/octet-stream"
            val view = Intent(Intent.ACTION_VIEW)
                .setDataAndType(FileProvider.getUriForFile(this, "$packageName.files", file), kind)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            try {
                startActivity(view)
                return
            } catch (e: ActivityNotFoundException) {
                say(getString(R.string.no_viewer))
            }
        }
        saving = file
        saveAs.launch(file.name)
    }

    /* My vault: a KeePass file of the person's own, chosen on this phone and handed to a KeePass
     * app. Only its address is kept; off until turned on in Settings. */
    private fun vaults() = prefs.getBoolean("vaults", false)

    private fun myVault() {
        val kept = prefs.getString("vault", "").orEmpty()
        if (kept.isEmpty()) return pickVault.launch(arrayOf("*/*"))
        MaterialAlertDialogBuilder(this).setTitle(R.string.my_vault)
            .setItems(arrayOf(getString(R.string.vault_open_here), getString(R.string.open_vault), getString(R.string.vault_choose), getString(R.string.vault_stop))) { _, which ->
                when (which) {
                    0 -> editVault(Uri.parse(kept))
                    1 -> openVault(Uri.parse(kept))
                    2 -> pickVault.launch(arrayOf("*/*"))
                    else -> prefs.edit().remove("vault").apply()
                }
            }.show()
    }

    private fun openVault(at: Uri) {
        try {
            startActivity(Intent(Intent.ACTION_VIEW).setDataAndType(at, "application/octet-stream").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION))
        } catch (e: ActivityNotFoundException) {
            say(getString(R.string.no_viewer))
        } catch (e: SecurityException) {
            prefs.edit().remove("vault").apply()
            say(getString(R.string.vault_gone))
        }
    }

    private val pickVault = registerForActivityResult(ActivityResultContracts.OpenDocument()) { from ->
        if (from == null) return@registerForActivityResult
        // a KeePass file begins so
        val head = ByteArray(8)
        val kdbx = try {
            contentResolver.openInputStream(from)?.use { it.read(head) } == head.size &&
                head.contentEquals(byteArrayOf(0x03, 0xd9.toByte(), 0xa2.toByte(), 0x9a.toByte(), 0x67, 0xfb.toByte(), 0x4b, 0xb5.toByte()))
        } catch (e: IOException) {
            false
        } catch (e: SecurityException) {
            false
        }
        if (!kdbx) return@registerForActivityResult say(getString(R.string.vault_not))
        try {
            contentResolver.takePersistableUriPermission(from, Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
        } catch (e: SecurityException) {
            try {
                contentResolver.takePersistableUriPermission(from, Intent.FLAG_GRANT_READ_URI_PERMISSION)
            } catch (e: SecurityException) {
                // this phone's file app lends it for now only: it is chosen again next time
            }
        }
        prefs.edit().putString("vault", from.toString()).apply()
        buildMenu()
        myVault()
    }

    /** One's own vault on the app's screens, written back to the file it was read from. */
    private fun editVault(at: Uri) {
        fun load(): ByteArray = try {
            contentResolver.openInputStream(at)?.use { it.readBytes() } ?: throw IOException(getString(R.string.vault_gone))
        } catch (e: SecurityException) {
            throw IOException(getString(R.string.vault_gone))
        }
        fun write(bytes: ByteArray) {
            try {
                contentResolver.openOutputStream(at, "wt")?.use { it.write(bytes) } ?: throw VaultFile.Wrong("readonly")
            } catch (e: SecurityException) {
                throw VaultFile.Wrong("readonly")
            } catch (e: UnsupportedOperationException) {
                throw VaultFile.Wrong("readonly")
            }
        }
        VaultScreen(this, getString(R.string.my_vault), ::load, { old: ByteArray, new: ByteArray ->
            if (!load().contentEquals(old)) throw VaultFile.Wrong("stale")
            // the file as it was, kept in the app: a file elsewhere cannot be replaced in one step
            val before = File(filesDir, "vault-before.kdbx")
            before.writeBytes(old)
            write(new)
            if (!load().contentEquals(new)) {
                write(old)
                throw VaultFile.Wrong("check")
            }
        }).show()
    }

    /** Who waits for the file being chosen. */
    private var chosen: ((Chosen) -> Unit)? = null

    private val pickFile = registerForActivityResult(ActivityResultContracts.OpenDocument()) { from ->
        val then = chosen
        chosen = null
        if (from == null || then == null) return@registerForActivityResult
        thread {
            var name = from.lastPathSegment?.substringAfterLast('/') ?: "file"
            val data = try {
                contentResolver.query(from, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use {
                    if (it.moveToFirst()) it.getString(0)?.let { shown -> name = shown }
                }
                contentResolver.openInputStream(from)?.use { input -> readUpTo(input, DOWNLOAD_MAX) }
            } catch (e: IOException) {
                null
            } catch (e: SecurityException) {
                null
            }
            runOnUiThread { then(Chosen(name, data)) }
        }
    }

    /** Where the camera writes the picture being taken. */
    private fun shot() = File(cacheDir, "files/photo.jpg")

    private fun takePhoto(then: (Chosen) -> Unit) {
        chosen = then
        shot().apply { parentFile?.mkdirs(); delete() }
        try {
            camera.launch(FileProvider.getUriForFile(this, "$packageName.files", shot()))
        } catch (e: ActivityNotFoundException) {
            chosen = null
        }
    }

    private val camera = registerForActivityResult(ActivityResultContracts.TakePicture()) { taken ->
        val then = chosen
        chosen = null
        if (!taken || then == null) return@registerForActivityResult
        val name = "photo-" + java.text.SimpleDateFormat("yyyyMMdd-HHmmss", java.util.Locale.ROOT).format(java.util.Date()) + ".jpg"
        thread {
            val data = try {
                withoutPlace(shot())
                shot().inputStream().use { readUpTo(it, DOWNLOAD_MAX) }
            } catch (e: IOException) {
                null
            }
            shot().delete()
            runOnUiThread { then(Chosen(name, data)) }
        }
    }

    /** Takes out of a picture where it was taken: a ticket is read by others. */
    private fun withoutPlace(picture: File) {
        val exif = android.media.ExifInterface(picture.path)
        listOf("GPSLatitude", "GPSLatitudeRef", "GPSLongitude", "GPSLongitudeRef", "GPSAltitude", "GPSAltitudeRef",
            "GPSTimeStamp", "GPSDateStamp", "GPSProcessingMethod").forEach { exif.setAttribute(it, null) }
        exif.saveAttributes()
    }

    /** All of a stream, or null when it holds more than max. */
    private fun readUpTo(input: java.io.InputStream, max: Int): ByteArray? {
        val out = java.io.ByteArrayOutputStream()
        val buffer = ByteArray(64 * 1024)
        while (true) {
            val n = input.read(buffer)
            if (n < 0) return out.toByteArray()
            if (out.size() + n > max) return null
            out.write(buffer, 0, n)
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
        val open = repo
        when {
            drawer.isDrawerOpen(GravityCompat.START) -> drawer.closeDrawer(GravityCompat.START)
            signingIn != null -> if (web.canGoBack()) web.goBack() else {
                closeSignIn()
                home()
            }
            open != null && administering -> {
                administering = false
                refresh = { open.show() }
                open.show()
            }
            open != null -> if (!open.back()) closeProject()
            bar.title != getString(R.string.app_name) -> home()
            else -> super.onBackPressed()
        }
    }

    override fun onPause() {
        ticker.removeCallbacks(lookAgain)
        CookieManager.getInstance().flush() // keep the sign-in across restarts
        super.onPause()
    }

    private companion object {
        const val LOOK_EVERY = 6 * 3600 * 1000L
        const val HOME = 1
        const val SETTINGS = 3
        const val SIGNIN = 4
        const val SIGNOUT = 5
        const val NEW = 6
        const val ASK = 7
        const val CM_ADMIN = 9
        const val FOSSIL_UI = 10
        const val WEBAPP = 11
        const val MYVAULT = 12
        const val PAGE = 100
        const val PROJECT = 1000
        const val SITE = 100000
        const val DEFAULT_HUB = "https://configmagic.com/f/"
        const val RELEASES = "https://github.com/chris2fr/configmagic/releases/latest"
        val SECTIONS get() = listOf(
            Page.Home, Page.History, Page.Files(), Page.Branches, Page.Tags, Page.Tickets, Page.Wiki, Page.Forum, Page.Chat, Page.Downloads, Page.Search(""),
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
