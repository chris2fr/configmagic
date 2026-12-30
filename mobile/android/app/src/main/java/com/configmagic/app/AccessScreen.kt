package com.configmagic.app

import android.text.InputFilter
import android.text.InputType
import android.widget.EditText
import android.widget.ScrollView
import android.widget.Spinner
import androidx.appcompat.app.AppCompatActivity
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import org.json.JSONObject
import java.io.IOException
import kotlin.concurrent.thread

/**
 * The "ask for access" page as an Android screen: every project of the server, where the person
 * stands on each, and a request with a message for those they cannot open. The server proves who
 * is asking (the sign-in) and limits how often.
 */
class AccessScreen(
    private val activity: AppCompatActivity,
    private val scroll: ScrollView,
    private val api: AdminApi,
    /** A project to ask for straight away, or empty. */
    private val wanted: String,
    private val signIn: () -> Unit,
    private val create: (String) -> Unit,
    /** Only the form for a new project. */
    private val onlyNew: Boolean = false,
) {
    private fun s(id: Int, vararg args: Any) = activity.getString(id, *args)

    private fun blank(): Column {
        scroll.removeAllViews()
        return Column(activity).also { scroll.addView(it) }
    }

    fun load(ask: String = wanted) {
        val loading = blank()
        loading.text(s(R.string.loading))
        thread {
            var who = JSONObject()
            var projects = JSONObject()
            var mine: JSONObject? = null // null: a server too old to tell
            var templates: List<JSONObject> = listOf()
            var failure: IOException? = null
            try {
                who = api.get("/api/request/who")
                projects = api.get("/api/request/projects")
                mine = try { api.get("/api/request/mine") } catch (e: AdminApi.Refused) { if (e.missing) null else throw e }
                if (mine?.optBoolean("may_create") == true) templates = templates()
            } catch (e: IOException) {
                failure = e
            }
            activity.runOnUiThread {
                if (loading.parent !== scroll) return@runOnUiThread // the person has left
                val c = blank()
                val problem = failure
                if (problem != null) {
                    c.text(s(R.string.adm_failed, problem.message ?: ""))
                    if (problem is AdminApi.Refused && problem.signIn) c.button(R.string.sign_in, true) { signIn() }
                    c.button(R.string.reload) { load() }
                } else if (onlyNew) {
                    // a server that cannot make projects itself has a page of its own for asking
                    if (mine?.optBoolean("may_create") == true) newProject(c, templates) else elsewhere(c, who)
                    c.animal(R.drawable.animal_mouse)
                } else {
                    draw(c, who, projects, mine, templates)
                    if (ask.isNotEmpty()) request(ask)
                }
            }
        }
    }

    /** What a new project may start from, in the reader's language; none on a server without them. */
    private fun templates(): List<JSONObject> = try {
        val lang = activity.resources.configuration.locales[0].language
        val a = api.get("/api/request/new-project?lang=$lang").optJSONArray("templates")
        (0 until (a?.length() ?: 0)).mapNotNull { a?.optJSONObject(it) }
    } catch (e: IOException) {
        listOf()
    }

    private fun elsewhere(c: Column, who: JSONObject) {
        val page = who.optString("new_url")
        c.text(s(R.string.req_newq))
        if (page.isNotEmpty()) c.button(R.string.req_newlink) { create(page) }
    }

    private fun draw(c: Column, who: JSONObject, projects: JSONObject, mine: JSONObject?, templates: List<JSONObject>) {
        c.text(s(R.string.req_signed) + " " + who.optString("email"), true)
        if (mine != null) asked(c, mine)
        c.title(s(R.string.req_all))
        val list = projects.optJSONArray("projects")
        (0 until (list?.length() ?: 0)).mapNotNull { list?.optJSONObject(it) }.forEach { p ->
            val name = p.optString("name")
            c.text(name)
            if (p.optString("description").isNotEmpty()) c.text(p.optString("description"), true)
            when {
                p.optBoolean("allowed") -> c.text(s(R.string.req_have), true)
                p.optBoolean("asked") -> c.text(s(R.string.req_asked), true)
                else -> c.button(s(R.string.req_ask) + " · " + name) { request(name) }
            }
        }
        if (mine?.optBoolean("may_create") == true) {
            newProject(c, templates)
        } else if (who.optString("new_url").isNotEmpty()) {
            elsewhere(c, who)
        }
        c.button(R.string.reload) { load("") }
        c.animal(R.drawable.animal_mouse)
    }

    /** What this person has asked for, and where each stands. */
    private fun asked(c: Column, mine: JSONObject) {
        c.title(s(R.string.req_mine))
        val list = mine.optJSONArray("requests")
        val all = (0 until (list?.length() ?: 0)).mapNotNull { list?.optJSONObject(it) }
        if (all.isEmpty()) c.text(s(R.string.req_none), true)
        all.forEach { q ->
            val kind = if (q.optString("kind") == "project") R.string.req_kind_project else R.string.req_kind_access
            val state = when (q.optString("state")) {
                "accepted" -> R.string.req_st_accepted
                "refused" -> R.string.req_st_refused
                "failed" -> R.string.req_st_failed
                else -> R.string.req_st_waiting
            }
            c.text(s(kind) + " " + q.optString("name") + " · " + s(state))
            c.text(Times.show(q.optString("date")).take(10), true)
        }
    }

    private fun newProject(c: Column, templates: List<JSONObject>) {
        c.title(s(R.string.req_newlink))
        val name = c.field(R.string.req_new_name)
        val title = c.field(R.string.req_new_title, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES)
        val about = c.field(R.string.req_new_about, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES)
        val kinds = listOf("private", "protected", "public")
        val who = c.choice(listOf(s(R.string.req_vis_private), s(R.string.req_vis_group), s(R.string.req_vis_public)))
        var start: Spinner? = null
        if (templates.isNotEmpty()) {
            c.text(s(R.string.req_new_template), true)
            start = c.choice(listOf(s(R.string.req_new_empty)) + templates.map { it.optString("name") })
        }
        c.button(R.string.req_new_send, true) {
            if (about.text.toString().isBlank()) {
                about.error = s(R.string.req_new_needabout)
                return@button
            }
            val body = JSONObject().put("name", name.text.toString().trim()).put("description", about.text.toString())
                .put("title", title.text.toString().trim())
                .put("visibility", kinds[who.selectedItemPosition.coerceAtLeast(0)])
                .put("template", templates.getOrNull((start?.selectedItemPosition ?: 0) - 1)?.optString("id") ?: "")
                .put("lang", activity.resources.configuration.locales[0].language)
            thread {
                var accepted = false
                val error = try {
                    accepted = api.post("/api/request/new-project", body).optBoolean("accepted")
                    null
                } catch (e: IOException) {
                    e.message ?: ""
                }
                activity.runOnUiThread {
                    val said = when (error) {
                        null -> s(if (accepted) R.string.req_new_accepted else R.string.req_new_sent)
                        "name", "reserved" -> s(R.string.req_badname)
                        "taken" -> s(R.string.req_taken)
                        else -> s(R.string.req_fail) + " " + error
                    }
                    MaterialAlertDialogBuilder(activity).setMessage(said).setPositiveButton(R.string.adm_ok, null).show()
                    if (error == null) load("")
                }
            }
        }
    }

    private fun request(project: String) {
        val message = EditText(activity).apply {
            hint = s(R.string.req_message)
            inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES
            filters = arrayOf(InputFilter.LengthFilter(500))
            minLines = 2
        }
        MaterialAlertDialogBuilder(activity).setTitle(s(R.string.req_to, project)).setView(message)
            .setNegativeButton(R.string.adm_cancel, null)
            .setPositiveButton(R.string.req_send) { _, _ -> send(project, message.text.toString()) }
            .show()
    }

    private fun send(project: String, message: String) {
        val body = JSONObject().put("project", project).put("message", message).put("service", "")
        thread {
            val error = try {
                api.post("/api/request", body)
                null
            } catch (e: IOException) {
                e.message ?: ""
            }
            activity.runOnUiThread {
                MaterialAlertDialogBuilder(activity)
                    .setMessage(if (error == null) s(R.string.req_sent) else s(R.string.req_fail) + " " + error)
                    .setPositiveButton(R.string.adm_ok, null).show()
                if (error == null) load("")
            }
        }
    }
}
