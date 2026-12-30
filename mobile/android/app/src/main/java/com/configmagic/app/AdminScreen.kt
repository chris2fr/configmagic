package com.configmagic.app

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.text.InputType
import android.widget.EditText
import android.widget.ScrollView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import org.json.JSONObject
import java.io.IOException
import kotlin.concurrent.thread

private val CAPS = listOf("g", "o", "h", "j", "k", "m", "r", "n", "w", "c", "i", "p", "t", "2", "3", "a", "s")

/** What the server says about one project; a part it could not give is null. */
private class State(
    val name: String,
    val global: Boolean,
    val requests: JSONObject?,
    val visibility: String?,
    val emails: JSONObject?,
    val users: JSONObject?,
    val skin: JSONObject?,
)

/**
 * Configmagic's administration of one project, as Android screens: access requests, who may see
 * it, the access list, the accounts and the appearance. The same calls as the web page.
 */
class AdminScreen(
    private val activity: AppCompatActivity,
    private val scroll: ScrollView,
    private val api: AdminApi,
    private val project: String,
    private val signIn: () -> Unit,
) {
    private fun s(id: Int, vararg args: Any) = activity.getString(id, *args)

    /** False once the person has gone to another screen: late answers are dropped. */
    private fun shown(column: Column) = column.parent === scroll

    private fun blank(): Column {
        scroll.removeAllViews()
        return Column(activity).also { scroll.addView(it) }
    }

    fun load() {
        val at = scroll.scrollY
        val c = blank()
        c.text(s(R.string.loading))
        thread {
            try {
                val me = api.get("/api/whoami")
                val names = me.getJSONArray("projects").let { a -> (0 until a.length()).map { a.getString(it) } }
                // a server may keep a project in a folder, such as fossil/<name>
                val name = names.firstOrNull { it == project } ?: names.singleOrNull { it.endsWith("/$project") }
                if (name == null) {
                    done(c) { it.text(s(R.string.adm_notyours) + " " + project) }
                    return@thread
                }
                fun part(path: String) = try { api.get(path, name) } catch (e: IOException) { null }
                val state = State(
                    name, me.optBoolean("global"), part("/api/requests"), part("/api/visibility")?.optString("visibility"),
                    part("/api/emails"), part("/api/users"), part("/api/skin")?.optJSONObject("skin"),
                )
                done(c) { draw(it, state); scroll.post { scroll.scrollTo(0, at) } }
            } catch (e: IOException) {
                done(c) {
                    it.text(s(R.string.adm_failed, e.message ?: ""))
                    if (e is AdminApi.Refused && e.signIn) it.button(R.string.sign_in, true) { signIn() }
                    it.button(R.string.reload) { load() }
                }
            } catch (e: org.json.JSONException) {
                done(c) { it.text(s(R.string.adm_failed, e.message ?: "")) }
            }
        }
    }

    /** Replaces "loading" by what draw puts, unless the person has left. */
    private fun done(loading: Column, draw: (Column) -> Unit) = activity.runOnUiThread {
        if (shown(loading)) draw(blank())
    }

    // ---- changes ----

    /** Sends one change, then shows the project as the server now has it. */
    private fun act(name: String, path: String, vararg fields: Pair<String, Any>, then: (JSONObject) -> Unit = {}) {
        val body = JSONObject().put("project", name)
        fields.forEach { body.put(it.first, it.second) }
        thread {
            val answer = try {
                api.post(path, body)
            } catch (e: IOException) {
                activity.runOnUiThread {
                    MaterialAlertDialogBuilder(activity).setMessage(s(R.string.adm_failed, e.message ?: ""))
                        .setPositiveButton(R.string.adm_ok, null).show()
                }
                return@thread
            }
            activity.runOnUiThread { then(answer) }
        }
    }

    private fun confirm(title: String, message: String, yes: () -> Unit) {
        MaterialAlertDialogBuilder(activity).setTitle(title).setMessage(message)
            .setNegativeButton(R.string.adm_cancel, null)
            .setPositiveButton(R.string.adm_ok) { _, _ -> yes() }.show()
    }

    private fun toast(id: Int) = Toast.makeText(activity, id, Toast.LENGTH_LONG).show()

    /** A generated password is shown once, and can be copied. */
    private fun password(answer: JSONObject) {
        load()
        val pw = answer.optString("password")
        if (pw.isEmpty()) return
        MaterialAlertDialogBuilder(activity).setTitle(R.string.adm_shown)
            .setMessage(answer.optString("login") + "\n\n" + pw)
            .setCancelable(false)
            .setNeutralButton(R.string.adm_copy) { _, _ ->
                val clip = activity.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                clip.setPrimaryClip(ClipData.newPlainText("password", pw))
            }
            .setPositiveButton(R.string.adm_ok, null).show()
    }

    // Fossil's own names for who is who; its letters are under Details
    private val roles = listOf(
        R.string.adm_anonymous to "p", R.string.adm_subscriber to "7p", R.string.adm_developer to "v",
        R.string.adm_reader to "u", R.string.adm_moderator to "v5lq", R.string.adm_administrator to "a",
    )

    private fun roleName(caps: String): String = s(
        when {
            'a' in caps || 's' in caps -> R.string.adm_administrator
            caps.any { it in "5lq" } -> R.string.adm_moderator
            'v' in caps || 'i' in caps -> R.string.adm_developer
            'u' in caps -> R.string.adm_reader
            caps == "p" -> R.string.adm_anonymous
            '7' in caps && caps.all { it in "7p" } -> R.string.adm_subscriber
            caps.any { it in "ghjor2" } && caps.all { it in "ghjoprz27" } -> R.string.adm_reader
            else -> R.string.adm_custom
        },
    )

    private fun rights(name: String, login: String, caps: String) {
        val names = (roles.map { s(it.first) } + s(R.string.adm_details)).toTypedArray()
        MaterialAlertDialogBuilder(activity).setTitle(s(R.string.adm_rightsfor) + " " + login)
            .setItems(names) { _, i ->
                if (i < roles.size) act(name, "/api/users/caps", "email" to login, "caps" to roles[i].second) { load() }
                else letters(name, login, caps)
            }
            .setNegativeButton(R.string.adm_cancel, null)
            .show()
    }

    private fun letters(name: String, login: String, caps: String) {
        val on = BooleanArray(CAPS.size) { CAPS[it] in caps }
        val labels = CAPS.map { cap ->
            s(activity.resources.getIdentifier("adm_cap_$cap", "string", activity.packageName)) + "  ($cap)"
        }.toTypedArray()
        val other = caps.filter { it.toString() !in CAPS }
        val extra = EditText(activity).apply {
            hint = s(R.string.adm_other)
            inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
            setText(other)
        }
        MaterialAlertDialogBuilder(activity).setTitle(s(R.string.adm_rightsfor) + " " + login)
            .setMultiChoiceItems(labels, on) { _, i, checked -> on[i] = checked }
            .setView(extra)
            .setNegativeButton(R.string.adm_cancel, null)
            .setPositiveButton(R.string.adm_ok) { _, _ ->
                val chosen = CAPS.filterIndexed { i, _ -> on[i] }.joinToString("") + extra.text.toString().trim()
                act(name, "/api/users/caps", "email" to login, "caps" to chosen) { load() }
            }.show()
    }

    // ---- the screen ----

    private fun draw(c: Column, state: State) {
        requests(c, state)
        visibility(c, state)
        emails(c, state)
        users(c, state)
        appearance(c, state)
        c.button(R.string.reload) { load() }
        c.animal(R.drawable.animal_dog)
    }

    private fun Column.each(object_: JSONObject?, key: String, one: (JSONObject) -> Unit) {
        val a = object_?.optJSONArray(key)
        if (a == null) {
            text("—")
            return
        }
        (0 until a.length()).mapNotNull { a.optJSONObject(it) }.forEach(one)
    }

    private fun requests(c: Column, state: State) {
        c.title(s(R.string.adm_requests))
        val r = state.requests
        if (r != null && !r.optBoolean("configured")) c.text(s(R.string.adm_rqoff), true)
        else if (r?.optJSONArray("requests")?.length() == 0) c.text(s(R.string.adm_rqnone), true)
        c.each(r, "requests") { q ->
            c.text(q.optString("email"))
            val about = listOf(q.optString("service"), Times.show(q.optString("date")).take(10), q.optString("message"))
            c.text(about.filter { it.isNotEmpty() }.joinToString("\n"), true)
            c.button(R.string.adm_accept, true) {
                act(state.name, "/api/requests/accept", "id" to q.optString("id")) { toast(R.string.adm_rqaccepted); load() }
            }
            c.button(R.string.adm_refuse) {
                confirm(s(R.string.adm_refuse), q.optString("email")) {
                    act(state.name, "/api/requests/refuse", "id" to q.optString("id")) { toast(R.string.adm_rqrefused); load() }
                }
            }
        }
    }

    private fun visibility(c: Column, state: State) {
        val now = state.visibility ?: return
        c.title(s(R.string.adm_visibility))
        val values = listOf("private", "protected", "public")
        val labels = listOf(s(R.string.adm_vispriv), s(R.string.adm_visprot), s(R.string.adm_vispub))
        val help = listOf(R.string.adm_vishelp_private, R.string.adm_vishelp_protected, R.string.adm_vishelp_public)
        val at = values.indexOf(now).coerceAtLeast(0)
        c.button(labels[at] + " ▾") {
            MaterialAlertDialogBuilder(activity).setTitle(R.string.adm_visibility)
                .setSingleChoiceItems(labels.toTypedArray(), at) { dialog, i ->
                    dialog.dismiss()
                    if (i == at) return@setSingleChoiceItems
                    confirm(labels[i], s(help[i])) {
                        act(state.name, "/api/visibility/set", "visibility" to values[i]) { load() }
                    }
                }.show()
        }
        c.text(s(help[at]), true)
    }

    private fun emails(c: Column, state: State) {
        c.title(s(R.string.adm_emails))
        c.each(state.emails, "emails") { e ->
            val address = e.optString("email")
            val label = when {
                e.optBoolean("everyone") -> s(R.string.adm_everyonelab) + " ($address)"
                e.optBoolean("pattern") -> s(R.string.adm_domainlab) + " " + address.drop(2) + " ($address)"
                else -> address + " · " + s(R.string.adm_account) + ": " + s(if (e.optBoolean("has_account")) R.string.adm_yes else R.string.adm_no)
            }
            c.button("$label   ✕") {
                confirm(s(R.string.adm_rm), address) { act(state.name, "/api/emails/remove", "email" to address) { load() } }
            }
        }
        val add = c.field(R.string.adm_email, "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS)
        c.button(R.string.adm_add, true) {
            val typed = add.text.toString().trim()
            if (typed.isNotEmpty()) act(state.name, "/api/emails/add", "email" to typed) { load() }
        }
        c.button(R.string.adm_everyone) {
            confirm(s(R.string.adm_everyone), s(R.string.adm_everyoneq)) { act(state.name, "/api/emails/add", "email" to "*@*") { load() } }
        }
    }

    private fun users(c: Column, state: State) {
        c.title(s(R.string.adm_users))
        c.each(state.users, "users") { u ->
            val login = u.optString("login")
            val caps = u.optString("caps")
            c.button("$login · ${roleName(caps)}") {
                val choices = arrayOf(s(R.string.adm_rights), s(R.string.adm_reset), s(R.string.adm_del))
                MaterialAlertDialogBuilder(activity).setTitle(login).setItems(choices) { _, i ->
                    when (i) {
                        0 -> rights(state.name, login, caps)
                        1 -> confirm(s(R.string.adm_reset), login) { act(state.name, "/api/users/password", "email" to login) { password(it) } }
                        else -> confirm(s(R.string.adm_del), login) { act(state.name, "/api/users/delete", "email" to login) { load() } }
                    }
                }.show()
            }
        }
        val who = c.field(R.string.adm_email, "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS)
        c.button(R.string.adm_create, true) {
            val typed = who.text.toString().trim()
            if (typed.isNotEmpty()) act(state.name, "/api/users/create", "email" to typed) { password(it) }
        }
    }

    private fun appearance(c: Column, state: State) {
        val k = state.skin ?: return
        c.title(s(R.string.adm_appearance))
        c.text(
            if (!k.optBoolean("applied")) s(R.string.adm_skinnone) else buildString {
                append(k.optString("skin")).append(" v").append(k.optString("version")).append(" · ")
                append(
                    when {
                        k.optBoolean("up_to_date") -> s(R.string.adm_skinok)
                        k.optBoolean("newer") -> s(R.string.adm_skinnewer)
                        else -> s(R.string.adm_skinold) + " (v" + k.optString("latest") + ")"
                    },
                )
                if (k.optBoolean("edited")) append(" · ").append(s(R.string.adm_skinedited))
                if (k.optString("index_page").isNotEmpty()) append(" · / → ").append(k.optString("index_page"))
            },
            true,
        )
        val tags = listOf("", "en", "fr", "ar")
        val language = c.choice(listOf(s(R.string.adm_asis), "English", "Français", "العربية"))
        val wiki = c.check(R.string.adm_starterwiki)
        val home = c.field(R.string.adm_homepage, "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        fun choices() = arrayOf<Pair<String, Any>>(
            "lang" to tags[language.selectedItemPosition], "wiki" to wiki.isChecked, "index_page" to home.text.toString().trim(),
        )
        c.button(R.string.adm_previewskin) {
            act(state.name, "/api/skin/apply", *choices(), "dry_run" to true) { a ->
                MaterialAlertDialogBuilder(activity).setTitle(R.string.adm_skinpreview)
                    .setMessage(a.optString("message").replace("; ", "\n").replace(". ", ".\n"))
                    .setPositiveButton(R.string.adm_ok, null).show()
            }
        }
        c.button(R.string.adm_applyskin, true) {
            val chosen = choices()
            confirm(s(R.string.adm_applyskin), state.name) {
                act(state.name, "/api/skin/apply", *chosen) { toast(R.string.adm_skindone); load() }
            }
        }
        if (k.optBoolean("has_backup")) c.button(R.string.adm_restoreskin) {
            confirm(s(R.string.adm_restoreskin), state.name) {
                act(state.name, "/api/skin/restore") { toast(R.string.adm_skinrestored); load() }
            }
        }
    }
}
