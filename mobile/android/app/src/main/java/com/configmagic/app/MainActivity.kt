package com.configmagic.app

import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.view.Menu
import android.widget.ScrollView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.GravityCompat
import androidx.drawerlayout.widget.DrawerLayout
import com.google.android.material.appbar.MaterialToolbar
import com.google.android.material.navigation.NavigationView

/** Where the person is. A repository screen has its own menu. */
sealed class Screen {
    object Home : Screen()
    object Account : Screen()
    data class Clone(val url: String = "", val name: String = "") : Screen()
    object New : Screen()
    object Settings : Screen()
    data class Repo(val name: String, val tab: Tab = Tab.LOCAL) : Screen()
}

enum class Tab(val label: Int) { LOCAL(R.string.local), REMOTE(R.string.remote), SETTINGS(R.string.repo_settings) }

/**
 * The desktop app with Android screens: the same engine (Engine.kt, Api.kt), the same actions,
 * drawn with the phone's own controls.
 */
class MainActivity : AppCompatActivity() {

    lateinit var api: Api
        private set
    private var ready = false
    private lateinit var drawer: DrawerLayout
    private lateinit var bar: MaterialToolbar
    private lateinit var menu: NavigationView
    private lateinit var scroll: ScrollView
    private var screen: Screen = Screen.Home
    private var groups: List<String> = emptyList()

    /** Changes with every screen drawn: a late answer for a screen already left is dropped. */
    var drawn = 0
        private set

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.main)
        drawer = findViewById(R.id.drawer)
        bar = findViewById(R.id.bar)
        menu = findViewById(R.id.menu)
        scroll = findViewById(R.id.scroll)
        bar.setNavigationOnClickListener { drawer.openDrawer(GravityCompat.START) }
        menu.setNavigationItemSelectedListener { item ->
            drawer.closeDrawer(GravityCompat.START)
            chosen(item.itemId)
            true
        }
        splash(getString(R.string.starting))
        start(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (link(intent) != null) {
            Engine.stop() // the engine takes a link when it starts
            ready = false
            start(intent)
        }
    }

    private fun link(from: Intent?): String? = from?.dataString?.takeIf { it.startsWith("configmagic:") }

    private fun start(from: Intent?) {
        Engine.start(applicationContext, link(from), { url ->
            runOnUiThread {
                api = Api(url)
                ready = true
                show(screen)
                takeLink()
            }
        }, { url -> runOnUiThread { openOutside(url) } }, { why ->
            runOnUiThread {
                ready = false
                splash(getString(R.string.stopped) + "\n" + why)
            }
        })
    }

    private fun takeLink() = api.get("startlink", failed = {}) { a ->
        val l = (a as? org.json.JSONObject)?.optJSONObject("link") ?: return@get
        val here = l.optString("group")
        show(if (here.isNotEmpty()) Screen.Repo(here) else Screen.Clone(l.optString("url"), l.optString("name")))
    }

    private fun splash(message: String) {
        val c = Column(this)
        c.splash()
        c.text(message, true).gravity = android.view.Gravity.CENTER_HORIZONTAL
        scroll.removeAllViews()
        scroll.addView(c)
    }

    /** Draw a screen (again) and its menu. */
    fun show(next: Screen) {
        if (!ready) return
        screen = next
        drawn++
        val column = Column(this)
        scroll.removeAllViews()
        scroll.addView(column)
        bar.title = when (next) {
            is Screen.Home -> getString(R.string.app_name)
            is Screen.Account -> getString(R.string.account)
            is Screen.Clone -> getString(R.string.clone)
            is Screen.New -> getString(R.string.new_project)
            is Screen.Settings -> getString(R.string.settings)
            is Screen.Repo -> next.name
        }
        bar.subtitle = if (next is Screen.Repo) getString(next.tab.label) else null
        buildMenu()
        Screens(this, column).draw(next)
    }

    private fun buildMenu() {
        val m = menu.menu
        m.clear()
        val s = screen
        if (s is Screen.Repo) {
            // the menu of one repository: its pages, and the way out
            Tab.values().forEach { t ->
                m.add(1, TAB + t.ordinal, Menu.NONE, t.label).setCheckable(true).isChecked = t == s.tab
            }
            m.add(2, CLOSE, Menu.NONE, R.string.close_repo)
        } else {
            m.add(1, HOME, Menu.NONE, R.string.home)
            val projects = m.addSubMenu(R.string.projects)
            groups.forEachIndexed { i, name -> projects.add(2, PROJECT + i, Menu.NONE, name) }
            m.add(3, CLONE, Menu.NONE, R.string.clone)
            m.add(3, NEW, Menu.NONE, R.string.new_project)
            m.add(3, ACCOUNT, Menu.NONE, R.string.account)
            m.add(4, SETTINGS, Menu.NONE, R.string.settings)
            val sites = m.addSubMenu("ConfigMagic")
            SITES.forEachIndexed { i, site -> sites.add(5, SITE + i, Menu.NONE, if (site.first == "Access") getString(R.string.access) else site.first) }
        }
    }

    fun projects(names: List<String>) {
        groups = names
        buildMenu()
    }

    private fun chosen(id: Int) {
        val s = screen
        when {
            id == HOME || id == CLOSE -> show(Screen.Home)
            id == CLONE -> show(Screen.Clone())
            id == NEW -> show(Screen.New)
            id == ACCOUNT -> show(Screen.Account)
            id == SETTINGS -> show(Screen.Settings)
            id >= SITE -> openOutside(SITES[id - SITE].second)
            id >= PROJECT -> show(Screen.Repo(groups[id - PROJECT]))
            id >= TAB && s is Screen.Repo -> show(s.copy(tab = Tab.values()[id - TAB]))
        }
    }

    fun say(message: String) {
        if (message.isBlank()) return
        if (message.length < 80) Toast.makeText(this, message, Toast.LENGTH_LONG).show()
        else AlertDialog.Builder(this).setMessage(message).setPositiveButton(R.string.yes, null).show()
    }

    fun confirm(question: String, yes: () -> Unit) {
        AlertDialog.Builder(this).setMessage(question)
            .setPositiveButton(R.string.yes) { _, _ -> yes() }
            .setNegativeButton(R.string.cancel, null).show()
    }

    fun openOutside(address: String) {
        val uri = Uri.parse(address)
        if (uri.scheme != "https" && uri.scheme != "http") return
        try {
            startActivity(Intent(Intent.ACTION_VIEW, uri))
        } catch (e: ActivityNotFoundException) {
            say(address)
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        when {
            drawer.isDrawerOpen(GravityCompat.START) -> drawer.closeDrawer(GravityCompat.START)
            ready && screen != Screen.Home -> show(Screen.Home)
            else -> moveTaskToBack(true)
        }
    }

    private companion object {
        const val HOME = 1
        const val CLOSE = 2
        const val CLONE = 3
        const val NEW = 4
        const val ACCOUNT = 5
        const val SETTINGS = 6
        const val TAB = 10
        const val PROJECT = 100
        const val SITE = 10000
        val SITES = listOf(
            "www" to "https://www.configmagic.com/",
            "Fossil" to "https://fossil.configmagic.com/",
            "Admin" to "https://admin.configmagic.com/",
            "Access" to "https://acces.configmagic.com/",
            "resdigita.org" to "https://resdigita.org/",
        )
    }
}
