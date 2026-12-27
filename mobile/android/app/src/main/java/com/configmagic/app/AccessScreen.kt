package com.configmagic.app

import android.text.InputFilter
import android.text.InputType
import android.widget.EditText
import android.widget.ScrollView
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
            var failure: IOException? = null
            try {
                who = api.get("/api/request/who")
                projects = api.get("/api/request/projects")
                mine = try { api.get("/api/request/mine") } catch (e: AdminApi.Refused) { if (e.missing) null else throw e }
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
                } else {
                    draw(c, who, projects, mine)
                    if (ask.isNotEmpty()) request(ask)
                }
            }
        }
    }

    private fun draw(c: Column, who: JSONObject, projects: JSONObject, mine: JSONObject?) {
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
        val new = who.optString("new_url")
        if (mine?.optBoolean("may_create") == true) {
            newProject(c)
        } else if (new.isNotEmpty()) {
            c.text(s(R.string.req_newq))
            c.button(R.string.req_newlink) { create(new) }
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
            c.text(q.optString("date").take(10), true)
        }
    }

    private fun newProject(c: Column) {
        c.title(s(R.string.req_newlink))
        val name = c.field(R.string.req_new_name)
        val about = c.field(R.string.req_new_about, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_CAP_SENTENCES)
        val kinds = listOf("private", "protected", "public")
        val who = c.choice(listOf(s(R.string.req_vis_private), s(R.string.req_vis_group), s(R.string.req_vis_public)))
        c.button(R.string.req_new_send) {
            val body = JSONObject().put("name", name.text.toString().trim()).put("description", about.text.toString())
                .put("visibility", kinds[who.selectedItemPosition.coerceAtLeast(0)])
            thread {
                val error = try {
                    api.post("/api/request/new-project", body)
                    null
                } catch (e: IOException) {
                    e.message ?: ""
                }
                activity.runOnUiThread {
                    val said = when (error) {
                        null -> s(R.string.req_new_sent)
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
