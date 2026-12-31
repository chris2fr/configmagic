package com.configmagic.app

import android.view.inputmethod.EditorInfo
import android.net.Uri
import com.google.android.material.textfield.TextInputLayout
import com.google.android.material.chip.Chip
import android.widget.AdapterView
import android.widget.Spinner
import android.widget.Button
import android.view.ViewGroup
import android.text.InputType
import android.view.View
import android.widget.Toast
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.core.widget.doAfterTextChanged
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import com.google.android.material.textfield.TextInputEditText
import org.json.JSONArray
import org.json.JSONObject
import androidx.lifecycle.Lifecycle
import java.io.File
import java.text.Normalizer
import java.io.IOException
import kotlin.concurrent.thread

/** One screen inside a repository. */
sealed class Page {
    object Home : Page()
    object History : Page()
    data class Search(val words: String) : Page()
    data class Checkin(val id: String) : Page()
    data class Files(val ref: String = "trunk", val folder: String = "") : Page()
    data class FileText(val ref: String, val name: String) : Page()
    object Branches : Page()
    object Tags : Page()
    object Tickets : Page()
    data class Ticket(val id: String) : Page()
    object NewTicket : Page()
    object Wiki : Page()
    data class WikiPage(val name: String) : Page()
    data class EditPage(val name: String) : Page()
    object NewPage : Page()
    object Forum : Page()
    object Chat : Page()
    object Downloads : Page()
    data class Download(val name: String) : Page()
    data class Thread(val id: String) : Page()
    object NewThread : Page()
    data class EditPost(val thread: String, val post: String) : Page()
}

/** Kinds of file that are not to be read as text, even when they hold nothing but text. */
private fun isDocument(name: String) = name.substringAfterLast('.', "").lowercase() in
    setOf("pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "odt", "ods", "odp", "rtf")

/** The server takes and hands out no bigger download (uvMax). */
const val DOWNLOAD_MAX = 20 * 1024 * 1024

/** A file the person chose, to be added: its name and what it holds (null: too big, or unreadable). */
class Chosen(val name: String, val data: ByteArray?)

private const val MULTILINE = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES

/**
 * A repository on Android's own screens, from the server's read API (/api/repo/...). The server
 * decides what the person may read. Screens stack, so that "back" goes where one came from.
 */
class RepoScreen(
    private val activity: AppCompatActivity,
    private val scroll: ScrollView,
    private val api: AdminApi,
    val project: String,
    private val server: String,
    private val signIn: () -> Unit,
    private val view: (File) -> Unit,
    /** What the person may read, once the server has said. */
    private val rights: (JSONObject) -> Unit,
    private val heading: (String) -> Unit,
    private val done: () -> Unit,
    /** A downloaded file: to be opened by the phone's viewer, or saved where the person says. */
    private val hand: (File, Boolean) -> Unit,
    /** The person chooses a file of the phone; it comes back read, on the main thread. */
    private val choose: ((Chosen) -> Unit) -> Unit,
    /** The person takes a picture with the phone's camera; it comes back like a chosen file. */
    private val photo: ((Chosen) -> Unit) -> Unit,
    /** Fossil's own pages of the project, in the browser. */
    private val print: () -> Unit,
    private val share: () -> Unit,
    private val fossil: () -> Unit,
    /** The address of the project's own web pages. */
    private val site: () -> String,
    private val access: Pair<Int, Int>? = null,
) {
    private val stack = mutableListOf<Page>(Page.Home)
    private var drawn = 0
    /** What has been typed and not yet saved, kept when a screen is drawn again. */
    private val drafts = mutableMapOf<String, String>()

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

    /** A column whose links stay in the project: a wiki page here, its other addresses on its server. */
    private fun column() = Column(activity).also { c ->
        c.picture = { address, at, show -> picture(address, at, show) }
        c.follow = { address ->
            when {
                address.startsWith("/wiki?name=") -> into(Page.WikiPage(Uri.decode(address.removePrefix("/wiki?name=").substringBefore('&').replace("+", " "))))
                address.startsWith("/") -> open(activity, site().trimEnd('/') + address)
                else -> open(activity, address)
            }
        }
    }

    /** A picture of a page, fetched aside: the project's own with the person's sign-in. */
    private fun picture(address: String, at: At, show: (android.graphics.Bitmap?) -> Unit) {
        val source = pictureSource(address, site(), at) ?: return
        thread {
            val folder = File(activity.cacheDir, "pictures")
            val kept = try {
                folder.mkdirs()
                File.createTempFile("picture", null, folder)
            } catch (e: IOException) {
                return@thread
            }
            val bitmap = try {
                when (source) {
                    is Source.Web -> fetchWeb(source.address, kept)
                    is Source.Inline -> kept.writeBytes(inlineBytes(source.base64))
                    is Source.Download -> api.downloadFile(project, source.name, kept)
                    is Source.InCode -> api.download(project, source.ref, source.name, kept)
                    is Source.Attached -> api.ticketFile(project, source.ticket, source.name, kept)
                }
                drawn(kept)
            } catch (e: IOException) {
                null
            } catch (e: IllegalArgumentException) {
                null
            } finally {
                kept.delete() // what a private project holds is not left on the phone
            }
            activity.runOnUiThread { show(bitmap) }
        }
    }

    private fun blank(): Column {
        scroll.removeAllViews()
        return column().also { scroll.addView(it) }
    }

    /** A remark folds away under its heading and comes back, at a touch. */
    private fun fold(c: Column, head: TextView, body: List<View>, folded: String? = null): (Boolean) -> Unit {
        val name = head.text.toString().removePrefix("▾ ")
        val set = { folding: Boolean ->
            body.forEach { it.visibility = if (folding) View.GONE else View.VISIBLE; it.tag = if (folding) FOLDED else null }
            val first = if (folding) "\n" + (folded ?: firstLine(body)) else ""
            head.text = (if (folding) "▸ " else "▾ ") + name + first
        }
        head.setOnClickListener { set(body.firstOrNull()?.visibility == View.VISIBLE) }
        return set
    }

    /** "Fold all" and "Unfold all" above three texts or more; each text adds its own fold to the list. */
    private fun foldAll(c: Column, count: Int): MutableList<(Boolean) -> Unit> {
        val folds = mutableListOf<(Boolean) -> Unit>()
        if (count >= 3) {
            for ((word, folding) in listOf(R.string.fold_all to true, R.string.unfold_all to false)) {
                c.text(s(word), true).apply { gravity = android.view.Gravity.END; setOnClickListener { folds.forEach { it(folding) } } }
            }
        }
        return folds
    }

    /** What a folded remark still shows: its first line, 128 characters at most. */
    private fun firstLine(body: List<View>): String {
        val line = body.filterIsInstance<android.widget.TextView>().joinToString("\n") { it.text.toString() }.trim().substringBefore('\n').trim()
        return if (line.length > 128) line.take(128).trimEnd() + "…" else line
    }

    /** The ticket, page or thread on screen as a Markdown file, saved where the person says. */
    private fun exportMarkdown(page: Page) {
        val (what, params) = request(page)
        val lang = activity.resources.configuration.locales[0].language
        thread {
            var file: File? = null
            var failure: IOException? = null
            try {
                val answer = api.repo(what, project, *params, "md" to "1", "lang" to lang)
                if (!answer.has("markdown")) throw IOException(s(R.string.server_old))
                val folder = File(activity.cacheDir, "files").apply { mkdirs() }
                val name = answer.optString("name").substringAfterLast('/').takeIf { it.endsWith(".md") } ?: "export.md"
                file = File(folder, name).apply { writeText(answer.getString("markdown")) }
            } catch (e: IOException) {
                failure = e
            }
            activity.runOnUiThread {
                val made = file
                if (made != null) hand(made, true)
                else android.widget.Toast.makeText(activity, s(R.string.adm_failed, failure?.message ?: ""), android.widget.Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun request(page: Page): Pair<String, Array<Pair<String, String>>> = when (page) {
        Page.Home -> "home" to arrayOf()
        Page.History -> "history" to arrayOf()
        is Page.Search -> "search" to arrayOf("q" to page.words)
        is Page.Checkin -> "checkin" to arrayOf("id" to page.id)
        is Page.Files -> "files" to arrayOf("ref" to page.ref)
        is Page.FileText -> "file" to arrayOf("ref" to page.ref, "name" to page.name)
        Page.Branches -> "branches" to arrayOf()
        Page.Tags -> "tags" to arrayOf()
        Page.Tickets, Page.NewTicket -> "tickets" to arrayOf()
        is Page.Ticket -> "ticket" to arrayOf("id" to page.id)
        Page.Wiki, Page.NewPage -> "wiki" to arrayOf()
        is Page.WikiPage -> "page" to arrayOf("name" to page.name)
        is Page.EditPage -> "page" to arrayOf("name" to page.name)
        Page.Forum, Page.NewThread -> "forum" to arrayOf()
        is Page.Thread -> "thread" to arrayOf("id" to page.id)
        is Page.EditPost -> "thread" to arrayOf("id" to page.thread)
        Page.Chat -> "chat" to arrayOf()
        Page.Downloads, is Page.Download -> "uv" to arrayOf()
    }

    private fun title(page: Page): String = when (page) {
        Page.Home -> s(R.string.page_home)
        Page.History -> s(R.string.history)
        is Page.Search -> s(R.string.search_project)
        is Page.Checkin -> page.id.take(10)
        is Page.Files -> (if (page.ref == "trunk") "" else page.ref + " · ") + s(R.string.versioned_files)
        is Page.FileText -> page.name.substringAfterLast('/')
        Page.Branches -> s(R.string.branches)
        Page.Tags -> s(R.string.tags)
        Page.Tickets, is Page.Ticket -> s(R.string.tickets)
        Page.NewTicket -> s(R.string.new_ticket)
        Page.Wiki -> s(R.string.wiki)
        is Page.WikiPage -> page.name
        is Page.EditPage -> page.name
        Page.NewPage -> s(R.string.new_page)
        Page.Forum, is Page.Thread, Page.NewThread, is Page.EditPost -> s(R.string.forum)
        Page.Chat -> s(R.string.chat)
        Page.Downloads -> s(R.string.downloads)
        is Page.Download -> page.name.substringAfterLast('/')
    }

    /** Where one is, for printing and for sending the address. */
    val page: Page get() = stack.last()

    fun pageTitle() = title(stack.last())

    /** The words of the screen as drawn; its buttons, boxes and lists to choose from are left out. */
    fun pieces(): List<Piece> {
        val found = mutableListOf<Piece>()
        fun walk(v: View) {
            if ((v.visibility != View.VISIBLE && v.tag != FOLDED) || v is TextInputLayout || v is Button || v is Spinner || v is Chip) return
            if (v is TextView) {
                if (v.text.isNotBlank()) found.add(if (v.tag == HEADING) Piece.Heading(v.text.toString()) else Piece.Words(v.text.toString()))
                return
            }
            if (v !is ViewGroup) return
            // a form is not printed: its boxes and lists, and the words that only name them
            val children = (0 until v.childCount).map { v.getChildAt(it) }.let { all ->
                all.filterIndexed { i, c -> c !is TextView || c is Button || all.getOrNull(i + 1).let { it !is TextInputLayout && it !is Spinner } }
            }
            // a table's row: words side by side
            if (v is LinearLayout && v.orientation == LinearLayout.HORIZONTAL && children.size > 1 && children.all { it is TextView && it !is Button }) {
                found.add(Piece.Cells(children.map { (it as TextView).text.toString() }))
                return
            }
            children.forEach { walk(it) }
        }
        shown?.let { walk(it) }
        return found
    }

    /** Draws the top of the stack, asking the server again. */
    fun show() {
        val page = stack.last()
        val mine = ++drawn
        heading(title(page))
        val loading = blank()
        shown = loading
        chatLook = null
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
                shown = c
                if (a == null) failed(c, failure) else {
                    draw(c, page, a)
                    c.animal(R.drawable.animal_cat)
                    if (!watching) watch()
                }
            }
        }
    }

    /*
     * Live updates: the server holds the question "has this project changed?" until it has.
     * One thread per screen of the project, for as long as something of it is on the phone's
     * screen. A server that cannot say leaves the chat to its own clock.
     */
    @Volatile private var shown: View? = null
    @Volatile private var live = false
    private var watching = false
    private var chatLook: (() -> Unit)? = null

    private fun watch() {
        watching = true
        thread {
            var since = ""
            while (shown?.isAttachedToWindow == true) {
                if (!activity.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) {
                    Thread.sleep(3000)
                    continue
                }
                val asked = System.currentTimeMillis()
                val answer = try {
                    api.repo("wait", project, "since" to since)
                } catch (e: IOException) {
                    live = false
                    val refused = e as? AdminApi.Refused
                    if (refused != null && (refused.missing || refused.signIn || e.message == "unknown request")) break
                    Thread.sleep(30000)
                    continue
                }
                val stamp = answer.optString("stamp")
                if (stamp.isEmpty()) break
                val busy = answer.optBoolean("busy")
                live = !busy
                val changed = stamp != since
                if (changed) {
                    val first = since.isEmpty()
                    activity.runOnUiThread { refreshShown(first) }
                }
                since = stamp
                if (busy || (!changed && System.currentTimeMillis() - asked < 1000)) Thread.sleep(5000)
            }
            live = false
            activity.runOnUiThread { watching = false }
        }
    }

    /** What is on the screen, read again; never under someone's hands. */
    private fun refreshShown(chatOnly: Boolean) {
        val page = stack.last()
        if (page == Page.Chat) {
            chatLook?.invoke()
            return
        }
        val writing = page == Page.NewTicket || page == Page.NewPage || page == Page.NewThread ||
            page is Page.EditPage || page is Page.EditPost || page is Page.Download
        if (chatOnly || writing || activity.currentFocus is EditText || drafts.isNotEmpty() || !activity.hasWindowFocus()) return
        val mine = drawn
        thread {
            val (what, params) = request(page)
            val answer = try { api.repo(what, project, *params) } catch (e: IOException) { return@thread }
            activity.runOnUiThread {
                if (mine != drawn || shown?.isAttachedToWindow != true || activity.currentFocus is EditText) return@runOnUiThread
                val y = scroll.scrollY
                val c = blank()
                shown = c
                draw(c, page, answer)
                c.animal(R.drawable.animal_cat)
                scroll.post { scroll.scrollTo(0, y) }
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
        c.animal(R.drawable.animal_cat)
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

    /**
     * A list in the order chosen, narrowed by [keep], drawn again in place when either changes: the
     * server is not asked again. [controls] go above the choice of order. The order is remembered
     * for each kind of list; a null comparator leaves the list as it came.
     */
    private fun Column.ordered(
        key: String,
        list: List<JSONObject>,
        orders: List<Pair<Int, Comparator<JSONObject>?>>,
        controls: Column.(() -> Unit) -> Unit = {},
        keep: (JSONObject) -> Boolean = { true },
        draw: Column.(JSONObject) -> Unit,
    ) {
        nothing(list)
        if (list.isEmpty()) return
        val prefs = context.getSharedPreferences("ui", 0)
        var chosen = prefs.getInt("sort_$key", 0).coerceIn(0, orders.size - 1)
        val rows = Column(context).also { it.follow = follow }
        val redraw = {
            rows.removeAllViews()
            val kept = list.filter(keep)
            orders[chosen].second?.let { kept.sortedWith(it) }.let { it ?: kept }.forEach { rows.draw(it) }
        }
        if (list.size > 1) {
            controls(redraw)
            val spinner = choice(orders.map { s(R.string.order_by) + ": " + s(it.first) }, chosen)
            spinner.onItemSelectedListener = object : AdapterView.OnItemSelectedListener {
                override fun onItemSelected(parent: AdapterView<*>?, view: View?, position: Int, id: Long) {
                    if (position == chosen) return
                    chosen = position
                    prefs.edit().putInt("sort_$key", position).apply()
                    redraw()
                }

                override fun onNothingSelected(parent: AdapterView<*>?) {}
            }
        }
        addView(rows)
        redraw()
    }

    private fun by(field: String): Comparator<JSONObject> = compareBy(String.CASE_INSENSITIVE_ORDER) { it.optString(field) }

    private fun newestBy(field: String): Comparator<JSONObject> = compareByDescending { it.optString(field) }

    /** The words typed and the state chosen to narrow the tickets, kept while this project is shown.
     *  Until a state is chosen, the open ones. */
    private var soughtWords = ""
    private var soughtStatus: String? = null
    private var shownStatus = ""

    private fun matches(t: JSONObject): Boolean {
        if (shownStatus.isNotEmpty() && t.optString("status") != shownStatus) return false
        val all = fold(listOf("title", "status", "type", "subsystem").joinToString(" ") { t.optString(it) })
        return fold(soughtWords).split(Regex("\\s+")).all { it in all }
    }

    private fun fold(words: String) = Normalizer.normalize(words, Normalizer.Form.NFD).replace(Regex("\\p{M}"), "").lowercase()

    private fun Column.ticketControls(list: List<JSONObject>, redraw: () -> Unit) {
        val find = field(R.string.filter_tickets, soughtWords)
        find.doAfterTextChanged { soughtWords = it.toString(); redraw() }
        val states = list.map { it.optString("status") }.filter { it.isNotEmpty() && it != "null" }.distinct().sorted()
        // a state no ticket here has narrows nothing
        shownStatus = (soughtStatus ?: "Open").takeIf { it in states } ?: ""
        val spinner = choice(listOf(s(R.string.any_status)) + states, states.indexOf(shownStatus) + 1)
        spinner.onItemSelectedListener = object : AdapterView.OnItemSelectedListener {
            override fun onItemSelected(parent: AdapterView<*>?, view: View?, position: Int, id: Long) {
                val state = if (position == 0) "" else states[position - 1]
                if (state == shownStatus) return
                soughtStatus = state
                shownStatus = state
                redraw()
            }

            override fun onNothingSelected(parent: AdapterView<*>?) {}
        }
    }

    private fun Column.entry(e: JSONObject) {
        val type = e.optString("type")
        val kind = s(
            when (type) {
                "w", "e" -> R.string.wiki
                "t" -> R.string.tickets
                "f" -> R.string.forum
                "g" -> R.string.tags
                else -> R.string.versioned_files
            },
        )
        val about = "$kind · ${e.optString("user")} · ${Times.show(e.optString("date"))}"
        val open: (() -> Unit)? = if (type == "ci") ({ into(Page.Checkin(e.optString("id"))) }) else null
        // a wiki line is the page's name after "+" (new), ":" (changed) or "-" (removed)
        val words = plainComment(e.optString("comment"))
        row(if (type == "w" && words.isNotEmpty() && words[0] in "+:-") words.substring(1) else words, about, open)
    }

    private fun Column.draft(key: String, hint: Int, value: String = "", type: Int = InputType.TYPE_CLASS_TEXT): TextInputEditText {
        val box = field(hint, drafts[key] ?: value, type)
        box.doAfterTextChanged { if (it.toString() == value) drafts.remove(key) else drafts[key] = it.toString() }
        return box
    }

    /** A list to choose from; what the ticket holds now comes first if the server did not offer it. */
    private fun Column.pick(label: Int, a: JSONObject, field: String, now: String): () -> String {
        val offered = a.optJSONObject("choices")?.names(field) ?: listOf()
        val items = if (now.isEmpty() || now in offered) offered else listOf(now) + offered
        text(s(label), true)
        val spinner = choice(items, items.indexOf(now).coerceAtLeast(0))
        return { spinner.selectedItem?.toString() ?: "" }
    }

    /** A ticket's category (Fossil's "subsystem"), in the reader's language; none may be chosen. */
    private fun Column.category(a: JSONObject, now: String): () -> String {
        val offered = a.optJSONObject("choices")?.names("subsystem") ?: listOf()
        val values = listOf("") + (if (now.isEmpty() || now in offered) offered else listOf(now) + offered)
        val words = mapOf("app" to R.string.cat_app, "www" to R.string.cat_www, "com" to R.string.cat_com, "admin" to R.string.cat_admin, "sysadmin" to R.string.cat_sysadmin, "net" to R.string.cat_net, "org" to R.string.cat_org, "info" to R.string.cat_info, "gov" to R.string.cat_gov, "misc" to R.string.cat_misc)
        val labels = values.map { v -> words[v]?.let { "$v – ${s(it)}" } ?: v.ifEmpty { "—" } }
        text(s(R.string.category), true)
        val spinner = choice(labels, values.indexOf(now).coerceAtLeast(0))
        return { values.getOrElse(spinner.selectedItemPosition) { "" } }
    }

    /** What the person may do to a ticket: comment, and change its title, status, type and category. */
    private fun changes(c: Column, id: String, t: JSONObject, a: JSONObject) {
        val can = a.optJSONObject("can") ?: return
        val edit = can.optBoolean("ticket_edit")
        if (!edit && !can.optBoolean("ticket_comment")) return
        fun now(k: String) = if (t.isNull(k)) "" else t.optString(k)
        val comment = c.draft("$id/comment", R.string.comment, type = MULTILINE)
        val title = if (edit && t.has("title")) c.draft("$id/title", R.string.ticket_title, now("title")) else null
        val status = if (edit && t.has("status")) c.pick(R.string.status, a, "status", now("status")) else null
        val type = if (edit && t.has("type")) c.pick(R.string.type, a, "type", now("type")) else null
        val category = if (edit && a.optJSONObject("choices")?.has("subsystem") == true) c.category(a, now("subsystem")) else null
        c.saveTicket { body ->
            body.put("id", id).put("comment", comment.text.toString())
            // only what was changed is sent, so that someone else's change is not undone
            title?.text?.toString()?.let { if (it != now("title")) body.put("title", it) }
            status?.invoke()?.let { if (it != now("status")) body.put("status", it) }
            type?.invoke()?.let { if (it != now("type")) body.put("type", it) }
            category?.invoke()?.let { if (it != now("subsystem")) body.put("subsystem", it) }
        }
    }

    private fun newTicket(c: Column, a: JSONObject) {
        if (a.optJSONObject("can")?.optBoolean("ticket_new") != true) return
        val title = c.draft("new/title", R.string.ticket_title)
        val type = c.pick(R.string.type, a, "type", "")
        val category = if (a.optJSONObject("choices")?.has("subsystem") == true) c.category(a, "") else null
        val comment = c.draft("new/comment", R.string.description, type = MULTILINE)
        c.saveTicket { body -> body.put("title", title.text.toString()).put("type", type()).put("subsystem", category?.invoke() ?: "").put("comment", comment.text.toString()) }
    }

    /** A new thread of the forum, for someone who may post. */
    private fun newThread(c: Column, a: JSONObject) {
        if (a.optJSONObject("can")?.optBoolean("forum_post") != true) return
        val title = c.draft("forum/title", R.string.thread_title)
        val text = c.draft("forum/text", R.string.message, type = MULTILINE)
        c.post("forum/", { stack[stack.lastIndex] = Page.Forum }) { body ->
            body.put("title", title.text.toString()).put("text", text.text.toString())
        }
    }

    /** An answer to the thread, under its posts: it answers the opening one. */
    private fun reply(c: Column, id: String, a: JSONObject) {
        if (a.optJSONObject("can")?.optBoolean("forum_post") != true) return
        val first = a.list("posts").firstOrNull()?.optString("id") ?: return
        val text = c.draft("thread-$id/text", R.string.reply, type = MULTILINE)
        c.post("thread-$id/", {}) { body -> body.put("reply", first).put("text", text.text.toString()) }
    }

    /** Under a post, what the server says this person may do to it. */
    private fun moderate(c: Column, thread: String, p: JSONObject) {
        val can = p.optJSONObject("can") ?: return
        val id = p.optString("id")
        var said: TextView? = null
        fun act(what: String) = say(said, "/api/repo/forum/act", JSONObject().put("project", project).put("post", id).put("action", what)) {
            // refusing the post that opens a thread takes the thread away
            if (what == "reject" && p.optBoolean("opening") && p.optBoolean("waiting")) back() else show()
        }
        fun ask(what: String, button: Int, question: Int) = c.button(button) {
            MaterialAlertDialogBuilder(activity).setTitle(button).setMessage(question)
                .setNegativeButton(R.string.adm_cancel, null)
                .setPositiveButton(button) { _, _ -> act(what) }
                .show()
        }
        var any = false
        if (can.optBoolean("approve")) { c.button(R.string.approve_post, true) { act("approve") }; any = true }
        if (can.optBoolean("reject")) { ask("reject", R.string.reject_post, R.string.reject_post_sure); any = true }
        if (can.optBoolean("edit")) { c.button(R.string.edit_post) { into(Page.EditPost(thread, id)) }; any = true }
        if (can.optBoolean("delete")) { ask("delete", R.string.delete_post, R.string.delete_post_sure); any = true }
        if (any) said = c.text("")
    }

    /** A post being rewritten; the one opening a thread has the thread's title too. */
    private fun editPost(c: Column, page: Page.EditPost, a: JSONObject) {
        val p = a.list("posts").firstOrNull { it.optString("id") == page.post }
        if (p == null || p.optJSONObject("can")?.optBoolean("edit") != true) {
            c.text(s(R.string.nothing))
            return
        }
        val title = if (p.optBoolean("opening")) c.draft("edit-${page.post}/title", R.string.thread_title, a.optString("title")) else null
        val text = c.draft("edit-${page.post}/text", R.string.message, p.optString("text"), MULTILINE)
        c.save("/api/repo/forum/act", { at, answer ->
            drafts.keys.removeAll { it.startsWith("edit-${page.post}/") }
            if (answer.optBoolean("pending")) Toast.makeText(activity, s(R.string.post_pending), Toast.LENGTH_LONG).show()
            if (stack.last() == at) back()
        }) { body ->
            body.put("post", page.post).put("action", "edit").put("text", text.text.toString())
            title?.let { body.put("title", it.text.toString()) }
        }
    }

    private fun Column.post(drafted: String, gone: () -> Unit, fill: (JSONObject) -> Unit) = save("/api/repo/forum/save", { page, answer ->
        drafts.keys.removeAll { it.startsWith(drafted) }
        if (answer.optBoolean("pending")) Toast.makeText(activity, s(R.string.post_pending), Toast.LENGTH_LONG).show()
        if (stack.last() == page) {
            gone()
            show()
        }
    }, fill)

    private fun Column.saveTicket(fill: (JSONObject) -> Unit) = save("/api/repo/ticket/save", { page, answer ->
        val key = (page as? Page.Ticket)?.id ?: "new"
        drafts.keys.removeAll { it.startsWith("$key/") }
        if (stack.last() == page) {
            // a new ticket takes the place of the form
            if (page == Page.NewTicket) {
                val id = answer.optString("id")
                stack[stack.lastIndex] = if (id.isEmpty()) Page.Tickets else Page.Ticket(id)
            }
            show()
        }
    }, fill)

    /**
     * "Open vault", on a project whose unversioned files hold one: the KeePass file is fetched
     * and handed, to read, to the phone's KeePass app. Configmagic does not look inside it.
     */
    private fun Column.vaultButton() {
        val vault = ProjectVault(activity.filesDir, api, project, server)
        val here = Column(activity)
        here.setPadding(0, 0, 0, 0)
        addView(here)
        fun paint() {
            here.removeAllViews()
            val said = here.text("")
            fun fail(e: IOException) {
                said.text = when {
                    e is ProjectVault.Changed -> s(R.string.vault_changed)
                    (e as? AdminApi.Refused)?.signIn == true -> s(R.string.signin_first)
                    else -> s(R.string.adm_failed, e.message ?: "")
                }
            }
            fun <T> away(work: () -> T, then: (T) -> Unit) {
                said.text = s(R.string.vault_working)
                thread {
                    var got: T? = null
                    var failure: IOException? = null
                    try {
                        got = work()
                    } catch (e: IOException) {
                        failure = e
                    }
                    activity.runOnUiThread {
                        said.text = ""
                        failure?.let(::fail) ?: got?.let(then)
                    }
                }
            }
            here.button(R.string.vault_open_here, true) {
                away({ vault.fetch() }) {
                    VaultScreen(
                        activity, s(R.string.vault_of, project), vault::load, vault::store,
                        shared = true, admin = vault::admin,
                        saveCopy = {
                            val folder = File(activity.cacheDir, "files")
                            folder.deleteRecursively()
                            folder.mkdirs()
                            val name = project.substringAfterLast('/').trim('.').ifEmpty { "vault" } + "-secrets.kdbx"
                            hand(File(folder, name).also { vault.copy.copyTo(it, true) }, true)
                        },
                    ) { paint() }.show()
                }
            }
            if (vault.unsent()) {
                here.text(s(R.string.vault_unsent))
                here.button(R.string.vault_send) {
                    MaterialAlertDialogBuilder(activity).setTitle(R.string.vault_send_title)
                        .setMessage(s(R.string.vault_send_ask, project, server))
                        .setNegativeButton(R.string.vault_cancel, null)
                        .setPositiveButton(R.string.vault_send_yes) { _, _ ->
                            away({ vault.send() }) { locked ->
                                paint()
                                Toast.makeText(activity, if (locked) R.string.vault_sent else R.string.vault_sent_unlocked, Toast.LENGTH_LONG).show()
                            }
                        }.show()
                }
                here.button(R.string.vault_discard) {
                    MaterialAlertDialogBuilder(activity).setMessage(R.string.vault_discard_ask)
                        .setNegativeButton(R.string.vault_cancel, null)
                        .setPositiveButton(R.string.vault_discard) { _, _ -> vault.discard(); paint() }.show()
                }
            }
            // the phone's own KeePass app: what waits here, or else the server's copy
            here.button(R.string.open_vault) {
                away({
                    vault.fetch()
                    val folder = File(activity.cacheDir, "files")
                    // one file at a time is kept for the viewer, named after the project
                    folder.deleteRecursively()
                    folder.mkdirs()
                    File(folder, project.substringAfterLast('/').trim('.').ifEmpty { "vault" } + ".kdbx").also { vault.copy.copyTo(it, true) }
                }) { view(it) }
            }
        }
        if (vault.unsent()) paint() else thread {
            val has = try {
                api.repo("uv", project).list("files").any { it.optString("name") == VAULT }
            } catch (e: IOException) {
                false
            }
            if (has) activity.runOnUiThread { paint() }
        }
    }

    /** "Open" and "Save a copy": the file is fetched when one of them is pressed. */
    private fun Column.download(page: Page, path: String, fetch: (File) -> Unit) {
        var said: TextView? = null
        fun get(save: Boolean) {
            said?.text = s(R.string.loading)
            val folder = File(activity.cacheDir, "files")
            thread {
                var file: File? = null
                var failure: IOException? = null
                try {
                    // one file at a time is kept for the viewer
                    folder.deleteRecursively()
                    folder.mkdirs()
                    val name = path.substringAfterLast('/').takeIf { it != "." && it != ".." && it.isNotEmpty() } ?: "file"
                    File(folder, name).let { fetch(it); file = it }
                } catch (e: IOException) {
                    failure = e
                }
                activity.runOnUiThread {
                    if (stack.last() != page) return@runOnUiThread
                    val e = failure
                    said?.text = when {
                        e == null -> ""
                        (e as? AdminApi.Refused)?.missing == true -> s(R.string.server_old)
                        (e as? AdminApi.Refused)?.signIn == true -> s(R.string.signin_first)
                        else -> s(R.string.adm_failed, e.message ?: "")
                    }
                    if ((e as? AdminApi.Refused)?.signIn == true) signIn()
                    file?.let { hand(it, save) }
                }
            }
        }
        button(R.string.open, true) { get(false) }
        button(R.string.save_copy) { get(true) }
        said = text("")
    }

    /** A file chosen on the phone joins the downloads; one of the same name is replaced, once confirmed. */
    private fun addDownload(said: TextView?, there: List<String>) = choose { chosen ->
        val data = chosen.data
        val page = stack.last()
        if (page != Page.Downloads) return@choose
        if (data == null) {
            said?.text = s(R.string.download_too_big)
            return@choose
        }
        val name = plainName(chosen.name)
        fun send() {
            val body = JSONObject().put("project", project).put("name", name)
                .put("data", android.util.Base64.encodeToString(data, android.util.Base64.NO_WRAP))
            say(said, "/api/repo/uv/add", body) { if (stack.last() == page) show() }
        }
        if (name !in there) send()
        else MaterialAlertDialogBuilder(activity).setTitle(name).setMessage(R.string.download_replace)
            .setNegativeButton(R.string.adm_cancel, null)
            .setPositiveButton(R.string.adm_ok) { _, _ -> send() }
            .show()
    }

    /** A ticket's files: each to open or keep, and, for those who may, one more from the phone. */
    private fun attachments(c: Column, page: Page.Ticket, a: JSONObject) {
        val files = a.list("files")
        val may = a.optJSONObject("can")?.optBoolean("ticket_attach") == true
        if (files.isEmpty() && !may) return
        c.title(s(R.string.attachments))
        for (f in files) {
            val name = f.optString("name")
            c.text(name)
            c.text("${size(f.optLong("size"))} · ${f.optString("user")} · ${Times.show(f.optString("date"))}", true)
            if (f.optLong("size") > DOWNLOAD_MAX) c.text(s(R.string.download_too_big))
            else c.download(page, name) { api.ticketFile(project, page.id, name, it) }
        }
        if (!may) return
        var said: TextView? = null
        val there = files.map { it.optString("name") }
        val add: (Chosen) -> Unit = add@{ chosen ->
            if (stack.last() != page) return@add
            val data = chosen.data
            if (data == null) {
                said?.text = s(R.string.download_too_big)
                return@add
            }
            fun send() {
                val body = JSONObject().put("project", project).put("id", page.id).put("name", chosen.name)
                    .put("data", android.util.Base64.encodeToString(data, android.util.Base64.NO_WRAP))
                say(said, "/api/repo/ticket/attach", body) { if (stack.last() == page) show() }
            }
            if (chosen.name !in there) send()
            else MaterialAlertDialogBuilder(activity).setTitle(chosen.name).setMessage(R.string.attach_replace)
                .setNegativeButton(R.string.adm_cancel, null)
                .setPositiveButton(R.string.adm_ok) { _, _ -> send() }
                .show()
        }
        c.button(R.string.attach_photo) { photo(add) }
        c.button(R.string.attach_file) { choose(add) }
        said = c.text("")
    }

    /** One download: open it, keep a copy, or take it out. */
    private fun download(c: Column, page: Page.Download, a: JSONObject) {
        val f = a.list("files").firstOrNull { it.optString("name") == page.name }
        if (f == null) {
            c.text(s(R.string.nothing))
            return
        }
        head(c, s(R.string.downloads), page.name)
        c.text("${size(f.optLong("size"))} · ${Times.show(f.optString("date"))}", true)
        if (f.optLong("size") > DOWNLOAD_MAX) c.text(s(R.string.download_too_big))
        else c.download(page, page.name) { api.downloadFile(project, page.name, it) }
        if (a.optJSONObject("can")?.optBoolean("uv_write") != true) return
        var said: TextView? = null
        c.button(R.string.download_delete) {
            MaterialAlertDialogBuilder(activity).setTitle(R.string.download_delete).setMessage(page.name)
                .setNegativeButton(R.string.adm_cancel, null)
                .setPositiveButton(R.string.download_delete) { _, _ ->
                    say(said, "/api/repo/uv/delete", JSONObject().put("project", project).put("name", page.name)) { back() }
                }
                .show()
        }
        said = c.text("")
    }

    private fun size(bytes: Long) = android.text.format.Formatter.formatShortFileSize(activity, bytes)

    /** A new wiki page, or a change to one. What was typed remembers which version it changes. */
    private fun editor(c: Column, page: Page, a: JSONObject) {
        val old = (page as? Page.EditPage)?.name
        val key = if (old == null) "newpage" else "wiki/$old"
        if (a.optJSONObject("can")?.optBoolean(if (old == null) "wiki_new" else "wiki_edit") != true) return
        if (a.optBoolean("too_big")) {
            c.text(s(R.string.too_big))
            return
        }
        val now = a.optString("text")
        // the version the typing started from, however often the screen is drawn again
        val base = if (old == null) "" else drafts["$key/base"] ?: a.optString("id")
        if (old != null && base != a.optString("id")) c.text(s(R.string.page_changed))
        val name = if (old == null) c.draft("$key/name", R.string.page_name) else null
        // a page keeps its format; new ones are Markdown, and Fossil's own format is often not named
        val format = when (if (old == null) "text/x-markdown" else a.optString("mimetype")) {
            "text/x-markdown", "text/markdown" -> R.string.page_text
            "text/plain" -> R.string.page_text_plain
            else -> R.string.page_text_wiki
        }
        val text = c.draft("$key/text", format, now, MULTILINE)
        text.minLines = 12
        if (old != null) text.doAfterTextChanged { if (it.toString() == now) drafts.remove("$key/base") else drafts["$key/base"] = base }
        c.save("/api/repo/wiki/save", { from, answer ->
            drafts.keys.removeAll { it.startsWith("$key/") }
            if (stack.last() == from) {
                stack.removeAt(stack.lastIndex)
                // a new page is shown in place of the form; a changed one is already underneath
                if (old == null) stack.add(Page.WikiPage(answer.optString("name")))
                show()
            }
        }) { body -> body.put("name", old ?: name?.text.toString().trim()).put("text", text.text.toString()).put("base", base) }
        c.button(R.string.discard) {
            drafts.keys.removeAll { it.startsWith("$key/") }
            back()
        }
    }

    /** Renaming and deleting a wiki page, at its end. The server is asked first which pages link to it. */
    private fun tidy(c: Column, name: String, a: JSONObject) {
        val can = a.optJSONObject("can") ?: return
        if (!can.optBoolean("wiki_edit")) return
        var said: TextView? = null
        val base = a.optString("id")
        fun body(to: String?) = JSONObject().put("project", project).put("name", name).put("base", base).also { if (to != null) it.put("to", to) }

        fun ask(what: String, to: String?, title: String, about: Int, links: Int) {
            say(said, "/api/repo/wiki/$what", body(to).put("dry_run", true)) { first ->
                val list = first.names("links")
                val some = list.take(8).joinToString("\n") { "• $it" } + if (list.size > 8) "\n…" else ""
                MaterialAlertDialogBuilder(activity).setTitle(title)
                    .setMessage(s(about) + if (list.isEmpty()) "" else "\n\n" + s(links) + "\n" + some)
                    .setNegativeButton(R.string.adm_cancel, null)
                    .setPositiveButton(if (to == null) R.string.delete_page else R.string.rename_page) { _, _ ->
                        say(said, "/api/repo/wiki/$what", body(to)) { answer -> tidied(name, to, answer) }
                    }.show()
            }
        }
        if (can.optBoolean("wiki_new") && !a.optBoolean("too_big")) c.button(R.string.rename_page) {
            val field = EditText(activity).apply {
                setText(name)
                setSelection(name.length)
                hint = s(R.string.page_name)
                isSingleLine = true
            }
            MaterialAlertDialogBuilder(activity).setTitle(R.string.rename_page).setMessage(R.string.rename_help).setView(field)
                .setNegativeButton(R.string.adm_cancel, null)
                .setPositiveButton(R.string.adm_ok) { _, _ ->
                    val to = field.text.toString().trim()
                    if (to.isNotEmpty() && to != name) ask("rename", to, "$name → $to", R.string.rename_sure, R.string.rename_links)
                }.show()
        }
        c.button(R.string.delete_page) { ask("delete", null, name, R.string.delete_sure, R.string.delete_links) }
        said = c.text("")
    }

    /** After it: the page is shown under its new name, or no longer. */
    private fun tidied(name: String, to: String?, answer: JSONObject) {
        val begun = drafts.keys.filter { it.startsWith("wiki/$name/") }
        begun.forEach { k -> drafts.remove(k)?.let { if (to != null) drafts["wiki/$to/" + k.removePrefix("wiki/$name/")] = it } }
        val here = stack.last()
        for (i in stack.indices.reversed()) {
            if (stack[i] != Page.WikiPage(name)) continue
            if (to != null) stack[i] = Page.WikiPage(to) else stack.removeAt(i)
        }
        if (here == Page.WikiPage(name)) show()
        val failed = answer.names("failed")
        if (failed.isNotEmpty()) {
            MaterialAlertDialogBuilder(activity).setMessage(s(R.string.rename_failed) + "\n" + failed.joinToString("\n") { "• $it" })
                .setPositiveButton(R.string.adm_ok, null).show()
        }
    }

    /** Sends one request; what the server refuses is written in said. */
    private fun say(said: TextView?, path: String, body: JSONObject, then: (JSONObject) -> Unit) {
        val page = stack.last()
        said?.text = s(R.string.loading)
        thread {
            var answer = JSONObject()
            var failure: IOException? = null
            try {
                answer = api.post(path, body)
            } catch (e: IOException) {
                failure = e
            }
            activity.runOnUiThread {
                val e = failure
                val refused = e as? AdminApi.Refused
                said?.text = when {
                    e == null -> ""
                    refused?.missing == true -> s(R.string.server_old)
                    refused?.signIn == true -> s(R.string.signin_first)
                    else -> s(R.string.adm_failed, e.message ?: "")
                }
                if (refused?.signIn == true) signIn()
                // a question about a page the person has left would only surprise; a change is always followed up
                if (e == null && (stack.last() == page || !body.optBoolean("dry_run"))) then(answer)
            }
        }
    }

    /** The "save" button: what the server refuses is said under it, and nothing typed is lost. */
    private fun Column.save(path: String, saved: (Page, JSONObject) -> Unit, fill: (JSONObject) -> Unit) {
        var send: View? = null
        var said: TextView? = null
        send = button(R.string.save, true) {
            val body = JSONObject().put("project", project)
            fill(body)
            val page = stack.last()
            send?.isEnabled = false
            said?.text = s(R.string.loading)
            thread {
                var answer = JSONObject()
                var failure: IOException? = null
                try {
                    answer = api.post(path, body)
                } catch (e: IOException) {
                    failure = e
                }
                activity.runOnUiThread {
                    val e = failure
                    if (e == null) {
                        saved(page, answer)
                    } else {
                        send?.isEnabled = true
                        said?.text = if ((e as? AdminApi.Refused)?.signIn == true) s(R.string.signin_first) else s(R.string.adm_failed, e.message ?: "")
                        if ((e as? AdminApi.Refused)?.signIn == true) signIn()
                    }
                }
            }
        }
        said = text("")
    }

    /** Where one is among the files: "Files / folder / here", each step before the last one a link. */
    private fun crumbs(c: Column, ref: String, path: String) {
        val parts = if (path.isEmpty()) emptyList() else path.split('/')
        val names = listOf(s(R.string.files)) + parts
        c.crumbs(names) { step ->
            val target = Page.Files(ref, parts.take(step).joinToString("/"))
            // back to that folder if one came through it, so that "back" does not return here
            val at = stack.indexOf(target)
            if (at >= 0) {
                while (stack.lastIndex > at) stack.removeAt(stack.lastIndex)
                show()
            } else {
                stack[stack.lastIndex] = target
                show()
            }
        }
    }

    /**
     * The project's chat: the messages, a box to say something, and a new look at the server every
     * few seconds while the screen is in front. What is being typed stays where it is.
     */
    private fun chat(c: Column, a: JSONObject) {
        val mine = drawn
        val list = column().also { it.setPadding(0, 0, 0, 0) }
        c.addView(list)
        var last = -1
        fun toEnd() = scroll.post { scroll.scrollTo(0, c.height) }
        fun fill(answer: JSONObject) {
            val messages = answer.list("messages")
            val newest = messages.lastOrNull()?.optInt("id") ?: 0
            // nothing new and nothing taken away: the screen is left alone
            val mark = newest * 1000 + messages.size
            if (mark == last) return
            val follow = last == -1 || !scroll.canScrollVertically(1)
            last = mark
            list.removeAllViews()
            list.nothing(messages)
            messages.forEach { m ->
                list.text("${m.optString("user")} · ${Times.show(m.optString("date"))}", true)
                if (m.optString("text").isNotEmpty()) list.rich(m.optString("text"), "text/x-markdown")
                if (m.optString("file").isNotEmpty()) list.text("📎 " + m.optString("file"), true)
            }
            if (follow) toEnd()
        }
        var asking = false
        fun look() {
            if (asking) return
            asking = true
            thread {
                val answer = try { api.repo("chat", project) } catch (e: IOException) { null }
                activity.runOnUiThread {
                    asking = false
                    // a refusal or a lost network: what is shown stays, the next look may do better
                    if (mine == drawn && answer != null) fill(answer)
                }
            }
        }
        val every = object : Runnable {
            override fun run() {
                if (mine != drawn || !list.isAttachedToWindow) return
                if (!live && activity.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) look()
                list.postDelayed(this, 5000)
            }
        }
        val box = c.draft("chat", R.string.chat_message, type = MULTILINE)
        var said: TextView? = null
        c.button(R.string.chat_send, true) {
            val text = box.text.toString()
            if (text.isBlank()) return@button
            say(said, "/api/repo/chat/send", JSONObject().put("project", project).put("text", text)) {
                drafts.remove("chat")
                box.setText("")
                last = -1
                look()
            }
        }
        said = c.text("")
        chatLook = ::look
        fill(a)
        list.postDelayed(every, 5000)
    }

    /** Under Home's buttons, the project's own front page, chosen as the desktop app chooses it. */
    private fun frontPage(c: Column, short: String) {
        val mine = drawn
        val language = activity.resources.configuration.locales[0].language
        thread {
            val page = try {
                val names = api.repo("wiki", project).names("pages")
                val found = listOf("$language/index", "index", "en/index", short)
                    .firstNotNullOfOrNull { w -> names.firstOrNull { it.equals(w, ignoreCase = true) } } ?: return@thread
                api.repo("page", project, "name" to found)
            } catch (e: IOException) {
                return@thread // Home stands without it
            }
            activity.runOnUiThread {
                if (mine != drawn || shown !== c || page.optBoolean("too_big")) return@runOnUiThread
                c.rich(page.optString("text"), page.optString("mimetype"))
            }
        }
    }

    /** One line of the recap: what it says, and where it leads. */
    private class Latest(val title: String, val page: Page)

    /** The three newest of each kind on Home, as in the desktop app, filled in as the server answers. */
    private fun latest(c: Column, can: JSONObject) {
        val place = column()
        c.addView(place, LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT))
        thread {
            val kinds = mutableListOf<Triple<Int, Page, List<Latest>>>()
            fun kind(label: Int, section: Page, what: String, allowed: Boolean, rows: (JSONObject) -> List<Latest>) {
                if (!allowed) return
                try {
                    val three = rows(api.repo(what, project)).take(3)
                    if (three.isNotEmpty()) kinds.add(Triple(label, section, three))
                } catch (e: IOException) {
                    // that one is left out; its own screen says what is wrong
                }
            }
            kind(R.string.tickets, Page.Tickets, "tickets", can.optBoolean("tickets")) { a ->
                // Home is what is still to do: closed tickets are in the list of tickets, not here
                a.list("tickets").filter { !it.optString("status").equals("closed", ignoreCase = true) }.map { Latest(it.optString("title").ifEmpty { it.optString("id").take(10) }, Page.Ticket(it.optString("id"))) }
            }
            kind(R.string.wiki, Page.Wiki, "wiki", can.optBoolean("wiki")) { a ->
                val dates = a.optJSONObject("dates") ?: JSONObject()
                a.names("pages").sortedByDescending { dates.optString(it) }.map { Latest(it, Page.WikiPage(it)) }
            }
            kind(R.string.forum, Page.Forum, "forum", can.optBoolean("forum")) { a ->
                a.list("threads").map { Latest(it.optString("title").ifEmpty { it.optString("id").take(10) }, Page.Thread(it.optString("id"))) }
            }
            kind(R.string.downloads, Page.Downloads, "uv", can.optBoolean("files")) { a ->
                a.list("files").sortedByDescending { it.optString("date") }.map { Latest(it.optString("name"), Page.Download(it.optString("name"))) }
            }
            kind(R.string.commits, Page.History, "history", can.optBoolean("files")) { a ->
                a.list("entries").filter { it.optString("type") == "ci" }
                    .map { Latest(plainComment(it.optString("comment")).ifEmpty { it.optString("id").take(10) }, Page.Checkin(it.optString("id"))) }
            }
            activity.runOnUiThread {
                // nothing is added to a screen the person has left
                if (!place.isAttachedToWindow) return@runOnUiThread
                for ((label, section, rows) in kinds) {
                    place.title(s(label)).setOnClickListener { into(section) }
                    rows.forEach { row -> place.row(row.title) { into(row.page) } }
                    place.row("… " + s(R.string.more)) { into(section) } // the whole list
                }
            }
        }
    }

    /** Words to look for in this project; the keyboard's search key sends them. */
    private fun searchBox(c: Column, words: String = "") {
        val box = c.field(R.string.search_project, words, InputType.TYPE_CLASS_TEXT)
        box.imeOptions = EditorInfo.IME_ACTION_SEARCH
        box.setCompoundDrawablesRelativeWithIntrinsicBounds(R.drawable.ic_search, 0, 0, 0)
        box.compoundDrawablePadding = c.dp(8)
        box.setOnEditorActionListener { _, action, _ ->
            val typed = box.text.toString().trim()
            if (action != EditorInfo.IME_ACTION_SEARCH || typed.length < 2) false else {
                into(Page.Search(typed))
                true
            }
        }
    }

    /** The sections not in sight, in a drawer from the bottom. */
    private fun drawer(items: List<Triple<Int, CharSequence, () -> Unit>>) {
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(activity)
        val list = Column(activity)
        items.forEach { (icon, name, action) ->
            list.row(name) {
                sheet.dismiss()
                action()
            }.let { row ->
                val words = row.getChildAt(0) as TextView
                words.setCompoundDrawablesRelativeWithIntrinsicBounds(icon, 0, 0, 0)
                words.compoundDrawablePadding = list.dp(16)
            }
        }
        list.setPadding(list.dp(16), list.dp(8), list.dp(16), list.dp(16))
        sheet.setContentView(list)
        sheet.show()
    }

    /** The same top on every screen that is read: its kind, what can be done, its name. */
    private fun head(c: Column, kind: CharSequence, name: CharSequence, add: Pair<Int, () -> Unit>? = null, edit: Pair<Int, () -> Unit>? = null) {
        val tools = mutableListOf<Triple<Int, CharSequence, () -> Unit>>()
        add?.let { (word, action) -> tools.add(Triple(R.drawable.ic_add, s(word), action)) }
        edit?.let { (word, action) -> tools.add(Triple(R.drawable.ic_edit, s(word), action)) }
        val at = stack.last()
        if (at is Page.Ticket || at is Page.WikiPage || at is Page.Thread) tools.add(Triple(R.drawable.ic_markdown, s(R.string.export_markdown), { exportMarkdown(at) }))
        tools.add(Triple(R.drawable.ic_share, s(R.string.share), share))
        tools.add(Triple(R.drawable.ic_print, s(R.string.print), print))
        c.masthead(kind, name, tools)
    }

    private fun draw(c: Column, page: Page, a: JSONObject) {
        // a list is headed by the project it belongs to
        val own = project.substringAfterLast('/')
        when (page) {
            Page.Home -> {
                // the full name, the short one, and who may read it
                val short = project.substringAfterLast('/')
                val full = a.optString("title")
                val heading = c.title(if (full.isEmpty() || full == short) short else "$full ($short)")
                access?.let { (icon, word) ->
                    heading.setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, icon, 0)
                    heading.compoundDrawablePadding = (8 * activity.resources.displayMetrics.density).toInt()
                    heading.contentDescription = "${heading.text}, ${s(word)}"
                    // red private, green public, yellow protected, as everywhere; shades by theme
                    val night = activity.resources.configuration.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK == android.content.res.Configuration.UI_MODE_NIGHT_YES
                    heading.compoundDrawableTintList = android.content.res.ColorStateList.valueOf(android.graphics.Color.parseColor(
                        when (icon) {
                            R.drawable.ic_public -> if (night) "#57D993" else "#1B7A43"
                            R.drawable.ic_protected -> if (night) "#FFD24A" else "#8A6100"
                            else -> if (night) "#FF8A8A" else "#C62828"
                        }))
                }
                if (a.optString("description").isNotEmpty()) c.text(a.optString("description"))
                val can = a.optJSONObject("can")
                if (can?.optBoolean("files") == true) c.vaultButton()
                if (can != null) rights(can)
                // the order of the desktop app's buttons, as icons
                // the most used in sight, the rest in the drawer behind "…"
                val sections = mutableListOf<Triple<Int, CharSequence, () -> Unit>>()
                val more = mutableListOf<Triple<Int, CharSequence, () -> Unit>>()
                fun section(right: String?, icon: Int, name: Int, to: Page, list: MutableList<Triple<Int, CharSequence, () -> Unit>> = sections) {
                    if (right == null || can?.optBoolean(right) == true) list.add(Triple(icon, s(name)) { into(to) })
                }
                section("tickets", R.drawable.ic_sec_tickets, R.string.tickets, Page.Tickets)
                section("wiki", R.drawable.ic_sec_wiki, R.string.wiki, Page.Wiki)
                section("forum", R.drawable.ic_sec_forum, R.string.forum, Page.Forum)
                section("files", R.drawable.ic_sec_files, R.string.versioned_files, Page.Files())
                section("files", R.drawable.ic_sec_downloads, R.string.downloads, Page.Downloads, more)
                section(null, R.drawable.ic_sec_history, R.string.history, Page.History, more)
                section("files", R.drawable.ic_sec_branches, R.string.branches, Page.Branches, more)
                section("files", R.drawable.ic_sec_tags, R.string.tags, Page.Tags, more)
                if (more.isNotEmpty()) sections.add(Triple(R.drawable.ic_sec_more, s(R.string.more)) { drawer(more) })
                c.tiles(sections, 5)
                searchBox(c)
                latest(c, a.optJSONObject("can") ?: JSONObject())
                if (a.optJSONObject("can")?.optBoolean("wiki") == true) frontPage(c, short)
            }
            is Page.Search -> a.list("hits").let { list ->
                c.masthead(own, s(R.string.search_project), emptyList())
                searchBox(c, page.words)
                if (page.words.isNotEmpty()) c.nothing(list)
                list.forEach { h ->
                    val id = h.optString("id")
                    val (kind, to) = when (h.optString("kind")) {
                        "ticket" -> R.string.tickets to Page.Ticket(id)
                        "page" -> R.string.wiki to Page.WikiPage(id)
                        "thread" -> R.string.forum to Page.Thread(id)
                        "file" -> R.string.versioned_files to Page.FileText("trunk", id)
                        "download" -> R.string.downloads to Page.Download(id)
                        else -> R.string.commits to Page.Checkin(id)
                    }
                    val about = listOf(s(kind), h.optString("about")).filter { it.isNotEmpty() }
                    c.row(h.optString("title").ifEmpty { id.take(10) }, about.joinToString(" · ")) { into(to) }
                }
            }
            Page.History -> a.list("entries").let { list -> head(c, own, s(R.string.history)); c.nothing(list); list.forEach { c.entry(it) } }
            is Page.Checkin -> {
                a.optJSONObject("entry")?.let { e ->
                    val said = plainComment(e.optString("comment"))
                    val first = said.trim().substringBefore('\n')
                    head(c, s(R.string.history), first.ifEmpty { page.id.take(10) })
                    if (said.trim() != first) c.text(said)
                    c.text("${e.optString("user")} · ${Times.show(e.optString("date"))}", true)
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
                head(c, own, page.folder.substringAfterLast('/').ifEmpty { s(R.string.versioned_files) })
                crumbs(c, page.ref, page.folder)
                c.nothing(here)
                here.filter { '/' in it }.map { it.substringBefore('/') }.distinct().forEach { folder ->
                    c.row("📁  $folder") { into(Page.Files(page.ref, prefix + folder)) }
                }
                here.filter { '/' !in it }.forEach { name ->
                    c.row("📄  $name") { into(Page.FileText(page.ref, prefix + name)) }
                }
            }
            Page.Downloads -> a.list("files").let { list ->
                var said: TextView? = null
                val add: Pair<Int, () -> Unit>? = if (a.optJSONObject("can")?.optBoolean("uv_write") != true) null
                else R.string.download_add to { addDownload(said, list.map { it.optString("name") }) }
                head(c, own, s(R.string.downloads), add)
                if (add != null) said = c.text("")
                val largest: Comparator<JSONObject> = compareByDescending { it.optLong("size") }
                c.ordered("uv", list, listOf(R.string.sort_name to null, R.string.sort_date to newestBy("date"), R.string.sort_size to largest)) { f ->
                    val name = f.optString("name")
                    row(name, "${size(f.optLong("size"))} · ${Times.show(f.optString("date")).take(10)}") { into(Page.Download(name)) }
                }
            }
            is Page.Download -> download(c, page, a)
            is Page.FileText -> {
                head(c, s(R.string.versioned_files), page.name.substringAfterLast('/'))
                crumbs(c, page.ref, page.name)
                c.download(page, page.name) { api.download(project, page.ref, page.name, it) }
                when {
                    a.optBoolean("binary") || isDocument(page.name) -> c.text(s(R.string.binary_file))
                    a.optBoolean("too_big") -> c.text(s(R.string.too_big))
                    page.name.endsWith(".md") -> c.rich(a.optString("text"), "text/x-markdown", At(page.ref, page.name.substring(0, page.name.lastIndexOf('/') + 1)))
                    else -> c.mono(a.optString("text"))
                }
            }
            Page.Branches -> a.list("branches").let { list ->
                head(c, own, s(R.string.branches))
                c.ordered("branches", list, listOf(R.string.sort_date to newestBy("date"), R.string.sort_name to by("name"))) { b ->
                    val closed = if (b.optInt("closed") != 0) " · " + s(R.string.closed) else ""
                    row(b.optString("name"), Times.show(b.optString("date")) + closed) { into(Page.Files(b.optString("name"))) }
                }
            }
            Page.Tags -> a.names("tags").let { list -> head(c, own, s(R.string.tags)); c.nothing(list); list.forEach { t -> c.row(t) { into(Page.Files(t)) } } }
            Page.Tickets -> a.list("tickets").let { list ->
                head(c, own, s(R.string.tickets), if (a.optJSONObject("can")?.optBoolean("ticket_new") == true) R.string.new_ticket to { into(Page.NewTicket) } else null)
                val orders = listOf(R.string.sort_date to null, R.string.sort_title to by("title"), R.string.sort_status to by("status"), R.string.sort_type to by("type"))
                c.ordered("tickets", list, orders, { redraw -> ticketControls(list, redraw) }, { list.size < 2 || matches(it) }) { t ->
                    val about = listOf(t.optString("status"), t.optString("type"), t.optString("subsystem"), Times.show(t.optString("date")).take(10)).filter { it.isNotEmpty() && it != "null" }
                    row(t.optString("title"), about.joinToString(" · ")) { into(Page.Ticket(t.optString("id"))) }
                }
            }
            is Page.Ticket -> {
                val t = a.optJSONObject("ticket") ?: JSONObject()
                // the pencil leads to the form that changes it, further down
                var form: View? = null
                val can = a.optJSONObject("can")
                val editable = can?.optBoolean("ticket_edit") == true || can?.optBoolean("ticket_comment") == true
                head(c, s(R.string.tickets), t.optString("title"), edit = if (editable) R.string.edit_page to { form?.let { v -> scroll.post { scroll.smoothScrollTo(0, v.top) } }; Unit } else null)
                val details = c.title("▾ " + s(R.string.ticket_details))
                val start = c.childCount
                t.keys().asSequence().filter { it !in listOf("title", "comment", "id") }.forEach { k ->
                    val v = if (t.isNull(k)) "" else t.optString(k)
                    if (v.isNotEmpty()) c.text("$k : $v", true)
                }
                fold(c, details, (start until c.childCount).map { c.getChildAt(it) }, listOf("status", "type").map { if (t.isNull(it)) "" else t.optString(it) }.filter { it.isNotEmpty() }.joinToString(" · "))
                if (!t.isNull("comment")) c.rich(t.optString("comment"), "text/x-markdown", At(":ticket:" + page.id))
                val folds = foldAll(c, a.list("remarks").size)
                a.list("remarks").forEach { r ->
                    val who = c.title("▾ " + listOf(r.optString("user"), Times.show(r.optString("date"))).filter { it.isNotEmpty() }.joinToString(" · "))
                    val format = r.optString("mimetype")
                    val first = c.childCount
                    c.rich(r.optString("text"), if (format == "text/x-markdown" || format == "text/x-fossil-wiki") format else "text/plain", At(":ticket:" + page.id))
                    folds += fold(c, who, (first until c.childCount).map { c.getChildAt(it) })
                }
                attachments(c, page, a)
                val before = c.childCount
                changes(c, page.id, t, a)
                if (c.childCount > before) form = c.getChildAt(before)
            }
            Page.NewTicket -> newTicket(c, a)
            Page.Wiki -> a.names("pages").let { names ->
                head(c, own, s(R.string.wiki), if (a.optJSONObject("can")?.optBoolean("wiki_new") == true) R.string.new_page to { into(Page.NewPage) } else null)
                // newest first unless asked otherwise; an older server sends no dates, so by name then
                val dates = a.optJSONObject("dates")?.takeIf { it.length() > 0 }
                val prefs = c.context.getSharedPreferences("ui", 0)
                val newest = dates != null && prefs.getString("wiki_order", "new") == "new"
                if (dates != null && names.size > 1) c.button(if (newest) R.string.wiki_by_name else R.string.wiki_newest) {
                    prefs.edit().putString("wiki_order", if (newest) "name" else "new").apply()
                    show()
                }
                val list = if (newest) names.sortedByDescending { dates?.optString(it) } else names
                c.nothing(list)
                list.forEach { n -> c.row(n, dates?.optString(n)?.takeIf { it.isNotEmpty() }?.let { Times.show(it) } ?: "") { into(Page.WikiPage(n)) } }
            }
            is Page.WikiPage -> {
                val editable = a.optJSONObject("can")?.optBoolean("wiki_edit") == true && !a.optBoolean("too_big")
                head(c, s(R.string.wiki), page.name, edit = if (editable) R.string.edit_page to { into(Page.EditPage(page.name)) } else null)
                // a first line that only repeats the name is not said twice
                var text = a.optString("text")
                val first = text.trimStart().substringBefore('\n').trim()
                if (first.startsWith("# ") && first.drop(2).trim().equals(page.name, ignoreCase = true)) text = text.trimStart().substringAfter('\n', "")
                if (a.optBoolean("too_big")) c.text(s(R.string.too_big)) else c.rich(text, a.optString("mimetype"))
                tidy(c, page.name, a)
            }
            is Page.EditPage, Page.NewPage -> editor(c, page, a)
            Page.NewThread -> newThread(c, a)
            Page.Forum -> a.list("threads").let { list ->
                head(c, own, s(R.string.forum), if (a.optJSONObject("can")?.optBoolean("forum_post") == true) R.string.new_thread to { into(Page.NewThread) } else null)
                c.ordered("forum", list, listOf(R.string.sort_date to newestBy("date"), R.string.sort_title to by("title"), R.string.sort_author to by("user"))) { t ->
                    val waiting = t.optInt("waiting")
                    val about = "${Times.show(t.optString("date"))} · ${t.optInt("posts")}" +
                        if (waiting > 0) " · " + s(R.string.posts_waiting, waiting) else ""
                    row(t.optString("title").ifEmpty { s(R.string.post_deleted) }, about) { into(Page.Thread(t.optString("id"))) }
                }
            }
            is Page.Thread -> {
                head(c, s(R.string.forum), a.optString("title"))
                val folds = foldAll(c, a.list("posts").size)
                a.list("posts").forEach { p ->
                    val who = c.title("▾ ${p.optString("user")} · ${Times.show(p.optString("date"))}")
                    val start = c.childCount
                    if (p.optBoolean("waiting")) c.text(s(R.string.post_waiting), true)
                    if (p.optBoolean("deleted")) c.text(s(R.string.post_deleted), true)
                    else c.rich(p.optString("text"), p.optString("mimetype"))
                    moderate(c, page.id, p)
                    folds += fold(c, who, (start until c.childCount).map { c.getChildAt(it) })
                }
                reply(c, page.id, a)
            }
            is Page.EditPost -> editPost(c, page, a)
            Page.Chat -> chat(c, a)
        }
    }
}
