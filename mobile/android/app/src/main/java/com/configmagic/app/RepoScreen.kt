package com.configmagic.app

import android.widget.ScrollView
import androidx.appcompat.app.AppCompatActivity
import org.json.JSONArray
import org.json.JSONObject
import java.io.IOException
import kotlin.concurrent.thread

/** One screen inside a repository. */
sealed class Page {
    object Home : Page()
    object History : Page()
    data class Checkin(val id: String) : Page()
    data class Files(val ref: String = "trunk", val folder: String = "") : Page()
    data class FileText(val ref: String, val name: String) : Page()
    object Branches : Page()
    object Tags : Page()
    object Tickets : Page()
    data class Ticket(val id: String) : Page()
    object Wiki : Page()
    data class WikiPage(val name: String) : Page()
    object Forum : Page()
    data class Thread(val id: String) : Page()
}

/**
 * A repository on Android's own screens, from the server's read API (/api/repo/...). The server
 * decides what the person may read. Screens stack, so that "back" goes where one came from.
 */
class RepoScreen(
    private val activity: AppCompatActivity,
    private val scroll: ScrollView,
    private val api: AdminApi,
    val project: String,
    private val signIn: () -> Unit,
    /** What the person may read, once the server has said. */
    private val rights: (JSONObject) -> Unit,
    private val heading: (String) -> Unit,
    private val done: () -> Unit,
) {
    private val stack = mutableListOf<Page>(Page.Home)
    private var drawn = 0

    private fun s(id: Int, vararg args: Any) = activity.getString(id, *args)

    /** From the menu: a section, one step above the repository's home. */
    fun open(page: Page) {
        stack.clear()
        stack.add(Page.Home)
        if (page != Page.Home) stack.add(page)
        show()
    }

    private fun into(page: Page) {
        stack.add(page)
        show()
    }

    /** False on the repository's home: there is nothing to go back to inside it. */
    fun back(): Boolean {
        if (stack.size < 2) return false
        stack.removeAt(stack.lastIndex)
        show()
        return true
    }

    private fun blank(): Column {
        scroll.removeAllViews()
        return Column(activity).also { scroll.addView(it) }
    }

    private fun request(page: Page): Pair<String, Array<Pair<String, String>>> = when (page) {
        Page.Home -> "home" to arrayOf()
        Page.History -> "history" to arrayOf()
        is Page.Checkin -> "checkin" to arrayOf("id" to page.id)
        is Page.Files -> "files" to arrayOf("ref" to page.ref)
        is Page.FileText -> "file" to arrayOf("ref" to page.ref, "name" to page.name)
        Page.Branches -> "branches" to arrayOf()
        Page.Tags -> "tags" to arrayOf()
        Page.Tickets -> "tickets" to arrayOf()
        is Page.Ticket -> "ticket" to arrayOf("id" to page.id)
        Page.Wiki -> "wiki" to arrayOf()
        is Page.WikiPage -> "page" to arrayOf("name" to page.name)
        Page.Forum -> "forum" to arrayOf()
        is Page.Thread -> "thread" to arrayOf("id" to page.id)
    }

    private fun title(page: Page): String = when (page) {
        Page.Home -> s(R.string.page_home)
        Page.History -> s(R.string.history)
        is Page.Checkin -> page.id.take(10)
        is Page.Files -> (if (page.ref == "trunk") "" else page.ref + " · ") + page.folder.ifEmpty { s(R.string.files) }
        is Page.FileText -> page.name.substringAfterLast('/')
        Page.Branches -> s(R.string.branches)
        Page.Tags -> s(R.string.tags)
        Page.Tickets, is Page.Ticket -> s(R.string.tickets)
        Page.Wiki -> s(R.string.wiki)
        is Page.WikiPage -> page.name
        Page.Forum, is Page.Thread -> s(R.string.forum)
    }

    /** Draws the top of the stack, asking the server again. */
    fun show() {
        val page = stack.last()
        val mine = ++drawn
        heading(title(page))
        val loading = blank()
        loading.text(s(R.string.loading))
        thread {
            val (what, params) = request(page)
            var answer: JSONObject? = null
            var failure: Exception? = null
            try {
                answer = api.repo(what, project, *params)
            } catch (e: IOException) {
                failure = e
            }
            activity.runOnUiThread {
                // the person may have gone elsewhere while the server answered
                if (mine != drawn || loading.parent !== scroll) return@runOnUiThread
                done()
                val c = blank()
                scroll.scrollTo(0, 0)
                val a = answer
                if (a == null) failed(c, failure) else draw(c, page, a)
            }
        }
    }

    private fun failed(c: Column, e: Exception?) {
        val refused = e as? AdminApi.Refused
        when {
            refused?.signIn == true -> {
                c.text(s(R.string.signin_first))
                c.button(R.string.sign_in, true) { signIn() }
            }
            refused?.missing == true -> c.text(s(R.string.server_old))
            else -> c.text(s(R.string.adm_failed, e?.message ?: ""))
        }
        c.button(R.string.reload) { show() }
    }

    private fun JSONObject.list(key: String): List<JSONObject> {
        val a = optJSONArray(key) ?: JSONArray()
        return (0 until a.length()).mapNotNull { a.optJSONObject(it) }
    }

    private fun JSONObject.names(key: String): List<String> {
        val a = optJSONArray(key) ?: JSONArray()
        return (0 until a.length()).map { a.optString(it) }
    }

    private fun Column.nothing(list: List<*>) {
        if (list.isEmpty()) text(s(R.string.nothing))
    }

    private fun Column.entry(e: JSONObject) {
        val type = e.optString("type")
        val kind = s(
            when (type) {
                "w", "e" -> R.string.wiki
                "t" -> R.string.tickets
                "f" -> R.string.forum
                "g" -> R.string.tags
                else -> R.string.files
            },
        )
        val about = "$kind · ${e.optString("user")} · ${e.optString("date").take(16)}"
        val open: (() -> Unit)? = if (type == "ci") ({ into(Page.Checkin(e.optString("id"))) }) else null
        // a wiki line is the page's name after "+" (new), ":" (changed) or "-" (removed)
        val words = plainComment(e.optString("comment"))
        row(if (type == "w" && words.isNotEmpty() && words[0] in "+:-") words.substring(1) else words, about, open)
    }

    private fun draw(c: Column, page: Page, a: JSONObject) {
        when (page) {
            Page.Home -> {
                c.title(project.substringAfterLast('/'))
                if (a.optString("description").isNotEmpty()) c.text(a.optString("description"))
                a.optJSONObject("can")?.let { can ->
                    rights(can)
                    if (can.optBoolean("files")) c.row(s(R.string.files)) { into(Page.Files()) }
                    if (can.optBoolean("wiki")) c.row(s(R.string.wiki)) { into(Page.Wiki) }
                    if (can.optBoolean("tickets")) c.row(s(R.string.tickets)) { into(Page.Tickets) }
                    if (can.optBoolean("forum")) c.row(s(R.string.forum)) { into(Page.Forum) }
                }
                c.row(s(R.string.history)) { into(Page.History) }
            }
            Page.History -> a.list("entries").let { list -> c.nothing(list); list.forEach { c.entry(it) } }
            is Page.Checkin -> {
                a.optJSONObject("entry")?.let { e ->
                    c.text(plainComment(e.optString("comment")))
                    c.text("${e.optString("user")} · ${e.optString("date")}", true)
                    c.mono(e.optString("id"))
                }
                a.list("files").forEach { f ->
                    val change = f.optString("change")
                    val label = s(when (change) { "added" -> R.string.added; "deleted" -> R.string.deleted; else -> R.string.changed })
                    val name = f.optString("name")
                    // the file as it was in this check-in is not asked for: its newest version is
                    c.row(name, label, if (change == "deleted") null else ({ into(Page.FileText("trunk", name)) }))
                }
            }
            is Page.Files -> {
                val prefix = if (page.folder.isEmpty()) "" else page.folder + "/"
                val here = a.names("files").filter { it.startsWith(prefix) }.map { it.removePrefix(prefix) }
                c.nothing(here)
                here.filter { '/' in it }.map { it.substringBefore('/') }.distinct().forEach { folder ->
                    c.row("📁  $folder") { into(Page.Files(page.ref, prefix + folder)) }
                }
                here.filter { '/' !in it }.forEach { name ->
                    c.row("📄  $name") { into(Page.FileText(page.ref, prefix + name)) }
                }
            }
            is Page.FileText -> {
                c.text(page.name, true)
                when {
                    a.optBoolean("binary") -> c.text(s(R.string.binary_file))
                    a.optBoolean("too_big") -> c.text(s(R.string.too_big))
                    page.name.endsWith(".md") -> c.text(markup(a.optString("text"), "text/x-markdown"))
                    else -> c.mono(a.optString("text"))
                }
            }
            Page.Branches -> a.list("branches").let { list ->
                c.nothing(list)
                list.forEach { b ->
                    val closed = if (b.optInt("closed") != 0) " · " + s(R.string.closed) else ""
                    c.row(b.optString("name"), b.optString("date").take(16) + closed) { into(Page.Files(b.optString("name"))) }
                }
            }
            Page.Tags -> a.names("tags").let { list -> c.nothing(list); list.forEach { t -> c.row(t) { into(Page.Files(t)) } } }
            Page.Tickets -> a.list("tickets").let { list ->
                c.nothing(list)
                list.forEach { t ->
                    val about = listOf(t.optString("status"), t.optString("type"), t.optString("date").take(10)).filter { it.isNotEmpty() && it != "null" }
                    c.row(t.optString("title"), about.joinToString(" · ")) { into(Page.Ticket(t.optString("id"))) }
                }
            }
            is Page.Ticket -> {
                val t = a.optJSONObject("ticket") ?: JSONObject()
                c.title(t.optString("title"))
                t.keys().asSequence().filter { it !in listOf("title", "comment", "id") }.forEach { k ->
                    val v = if (t.isNull(k)) "" else t.optString(k)
                    if (v.isNotEmpty()) c.text("$k : $v", true)
                }
                if (!t.isNull("comment")) c.text(t.optString("comment"))
                a.list("remarks").forEach { r ->
                    c.title("${r.optString("user")} · ${r.optString("date").take(16)}")
                    c.text(r.optString("text"))
                }
            }
            Page.Wiki -> a.names("pages").let { list -> c.nothing(list); list.forEach { n -> c.row(n) { into(Page.WikiPage(n)) } } }
            is Page.WikiPage -> c.text(markup(a.optString("text"), a.optString("mimetype")))
            Page.Forum -> a.list("threads").let { list ->
                c.nothing(list)
                list.forEach { t ->
                    c.row(t.optString("title"), "${t.optString("date").take(16)} · ${t.optInt("posts")}") { into(Page.Thread(t.optString("id"))) }
                }
            }
            is Page.Thread -> {
                c.title(a.optString("title"))
                a.list("posts").forEach { p ->
                    c.title("${p.optString("user")} · ${p.optString("date").take(16)}")
                    c.text(markup(p.optString("text"), p.optString("mimetype")))
                }
            }
        }
    }
}
