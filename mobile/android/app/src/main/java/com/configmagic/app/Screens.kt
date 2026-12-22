package com.configmagic.app

import android.text.InputType
import android.view.View
import android.widget.AdapterView
import org.json.JSONArray
import org.json.JSONObject

private fun JSONArray?.objects(): List<JSONObject> = if (this == null) emptyList() else (0 until length()).mapNotNull { optJSONObject(it) }
private fun JSONArray?.strings(): List<String> = if (this == null) emptyList() else (0 until length()).map { optString(it) }

/** One drawing of one screen into its column. */
class Screens(private val app: MainActivity, private val c: Column) {
    private val mine = app.drawn
    private val api get() = app.api
    private fun str(id: Int, vararg args: Any) = app.getString(id, *args)
    private fun current() = mine == app.drawn
    private fun fail(why: String) = app.say(why)

    private fun get(path: String, vararg p: Pair<String, String>, done: (Any?) -> Unit) =
        api.get(path, *p, failed = { if (current()) fail(it) }) { if (current()) done(it) }

    /** An action: says what came of it, then draws the screen again. */
    private fun act(path: String, vararg p: Pair<String, String>, then: Screen? = null) =
        api.post(path, *p, failed = { fail(it) }) { a ->
            app.say((a as? JSONObject)?.optString("text")?.ifEmpty { null } ?: str(R.string.done))
            if (then != null) app.show(then)
        }

    /** A part of the screen filled when its answer comes. */
    private fun part(): Column = Column(c.context).also { it.setPadding(0, 0, 0, 0); c.addView(it) }

    fun draw(s: Screen) {
        when (s) {
            is Screen.Home -> home()
            is Screen.Account -> account()
            is Screen.Clone -> clone(s)
            is Screen.New -> newProject()
            is Screen.Settings -> settings()
            is Screen.Repo -> when (s.tab) {
                Tab.LOCAL -> local(s)
                Tab.REMOTE -> remote(s)
                Tab.SETTINGS -> repoSettings(s)
            }
        }
    }

    private fun home() {
        c.splash()
        val list = part()
        get("groups") { a ->
            val all = (a as? JSONArray).objects()
            app.projects(all.filter { !it.optBoolean("missing") }.map { it.optString("name") })
            list.title(str(R.string.projects))
            if (all.isEmpty()) list.text(str(R.string.no_project))
            all.forEach { g ->
                val name = g.optString("name")
                val changed = g.optInt("changed")
                list.button(if (changed > 0) "$name ($changed)" else name) {
                    if (g.optBoolean("missing")) {
                        app.confirm(str(R.string.remove_q, name)) { act("group/forget", "group" to name, then = Screen.Home) }
                    } else app.show(Screen.Repo(name))
                }
            }
        }
        c.button(R.string.clone, true) { app.show(Screen.Clone()) }
        c.button(R.string.new_project) { app.show(Screen.New) }
    }

    private fun local(s: Screen.Repo) {
        val g = "group" to s.name
        c.button(R.string.open_fossil) { api.post("fossilui", g, failed = { fail(it) }) { a -> app.openOutside((a as JSONObject).optString("url")) } }
        c.title(str(R.string.pending))
        val changes = part()
        get("status", g) { a ->
            val o = a as JSONObject
            val files = o.optJSONArray("changes").strings() + o.optJSONArray("extras").strings().map { "+ $it" }
            changes.mono(if (files.isEmpty()) str(R.string.no_changes) else files.joinToString("\n"))
        }
        val message = c.field(R.string.commit_msg)
        c.button(R.string.commit, true) { act("commit", g, "message" to message.text.toString(), then = s) }
        val diff = part()
        c.button(R.string.diff) {
            get("diff", g) { a -> diff.removeAllViews(); diff.mono((a as JSONObject).optString("text").ifEmpty { str(R.string.no_changes) }) }
        }

        c.title(str(R.string.branches))
        val branches = part()
        get("branches", g) { a ->
            val all = (a as? JSONArray).objects()
            branches.text(str(R.string.current, all.firstOrNull { it.optBoolean("current") }?.optString("name") ?: ""))
            val others = all.filter { !it.optBoolean("current") }.map { it.optString("name") }
            if (others.isNotEmpty()) {
                val pick = branches.choice(others)
                branches.button(R.string.switch_branch) { act("switch", g, "name" to pick.selectedItem.toString(), then = s) }
                val close = branches.check(R.string.integrate)
                branches.button(R.string.merge) {
                    act("merge", g, "name" to pick.selectedItem.toString(), "integrate" to if (close.isChecked) "1" else "0", then = s)
                }
            }
            val fresh = branches.field(R.string.new_branch_name)
            branches.button(R.string.new_branch) { act("branch", g, "name" to fresh.text.toString().trim(), then = s) }
        }
        c.button(R.string.update_latest) { act("update", g, then = s) }
        c.button(R.string.undo) { app.confirm(str(R.string.undo_q)) { act("undo", g, then = s) } }
        val version = c.field(R.string.version)
        c.button(R.string.checkout_version) { act("rollback", g, "version" to version.text.toString().trim(), then = s) }
        activity(s.name, "local", R.string.history)
    }

    private fun activity(group: String, where: String, title: Int) {
        c.title(str(title))
        val list = part()
        api.get("activity", "group" to group, "where" to where, failed = { if (current()) list.text(it, true) }) { a ->
            if (!current()) return@get
            val entries = (a as JSONObject).optJSONArray("entries").objects()
            if (entries.isEmpty()) list.text(str(R.string.nothing_yet), true)
            entries.take(30).forEach { e ->
                val line = e.optString("time").take(16).replace('T', ' ') + "  " + e.optString("user") + (if (e.optBoolean("unsent")) "  ↑" else "") + "\n" + e.optString("text")
                val b = list.button(line) {
                    api.post("entry", "group" to group, "id" to e.optString("id"), "where" to where, failed = { fail(it) }) { r ->
                        app.openOutside((r as JSONObject).optString("url"))
                    }
                }
                b.textAlignment = View.TEXT_ALIGNMENT_TEXT_START
            }
        }
    }

    private fun remote(s: Screen.Repo) {
        val g = "group" to s.name
        val url = c.field(R.string.remote_url, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        get("remote", g) { a ->
            val found = Regex("(https?|ssh|file)://\\S+").find((a as JSONObject).optString("text"))?.value
            if (found != null) url.setText(found)
        }
        c.button(R.string.save) { act("remote", g, "url" to url.text.toString().trim(), then = s) }
        c.button(R.string.sync, true) { act("sync", g, then = s) }

        c.title(str(R.string.autosync))
        val values = listOf("off", "commit", "5", "15", "30", "60")
        val labels = listOf(R.string.off, R.string.on_commit, R.string.every_5, R.string.every_15, R.string.every_30, R.string.every_60).map { str(it) }
        val auto = part()
        get("syncmode", g) { a ->
            val now = values.indexOf((a as JSONObject).optString("mode")).coerceAtLeast(0)
            var known = now
            auto.choice(labels, now).onItemSelectedListener = object : AdapterView.OnItemSelectedListener {
                override fun onItemSelected(parent: AdapterView<*>?, view: View?, position: Int, id: Long) {
                    if (position == known) return
                    known = position
                    act("syncmode", g, "mode" to values[position])
                }

                override fun onNothingSelected(parent: AdapterView<*>?) {}
            }
        }
        val checks = part()
        c.button(R.string.check_autosync) {
            api.post("autosynccheck", g, failed = { fail(it) }) { a ->
                checks.removeAllViews()
                (a as JSONObject).optJSONArray("steps").objects().forEach { step ->
                    val mark = when (step.optString("status")) { "ok" -> "✓"; "fail" -> "✗"; else -> "–" }
                    checks.text("$mark ${step.optString("name")}\n${step.optString("detail")} ${step.optString("info")}".trim(), true)
                }
            }
        }

        val account = part()
        get("account", g) { a ->
            val o = a as JSONObject
            if (o.optString("address").isEmpty()) return@get
            account.title(str(R.string.account))
            account.text(if (o.optBoolean("signed_in")) str(R.string.signed_in) + " " + o.optString("who") else str(R.string.signed_out))
            if (!o.optBoolean("signed_in")) account.button(R.string.sign_in) { app.show(Screen.Account) }
            val user = account.field(R.string.fossil_user, o.optString("fossil_user"))
            val password = account.field(R.string.password, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD)
            account.button(R.string.save_login) {
                val body = JSONObject().put("user", user.text.toString()).put("password", password.text.toString())
                api.post("fossilaccount", g, body = body, failed = { fail(it) }) { app.say(str(R.string.saved)) }
            }
            account.button(R.string.open_remote) { get("remoteui", g) { r -> app.openOutside((r as JSONObject).optString("url")) } }
            if (o.optString("admin").isNotEmpty()) account.button(R.string.admin_remote) { app.openOutside(o.optString("admin")) }
        }
        activity(s.name, "server", R.string.server_history)
    }

    private fun repoSettings(s: Screen.Repo) {
        val g = "group" to s.name
        val name = c.field(R.string.name, type = InputType.TYPE_CLASS_TEXT)
        val description = c.field(R.string.description, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE)
        get("project", g) { a -> val o = a as JSONObject; name.setText(o.optString("name")); description.setText(o.optString("description")) }
        c.button(R.string.save_details, true) { act("project", g, "name" to name.text.toString(), "description" to description.text.toString()) }

        c.title(str(R.string.skin))
        val status = part()
        get("skin", g) { a ->
            val o = a as JSONObject
            status.text(if (o.optBoolean("applied")) str(R.string.skin_applied, o.optString("version"), o.optString("latest")) else str(R.string.skin_none, o.optString("latest")), true)
        }
        val languages = listOf("fr", "en", "ar")
        val lang = c.choice(listOf("Français", "English", "العربية"))
        val preview = part()
        c.button(R.string.skin_preview) {
            api.post("skinapply", g, "lang" to languages[lang.selectedItemPosition], "dry" to "1", failed = { fail(it) }) { a ->
                preview.removeAllViews(); preview.text((a as JSONObject).optString("text"), true)
            }
        }
        c.button(R.string.skin_apply) { act("skinapply", g, "lang" to languages[lang.selectedItemPosition], then = s) }
        c.button(R.string.skin_restore) { act("skinrestore", g, then = s) }

        c.title(s.name)
        c.button(R.string.forget) {
            app.confirm(str(R.string.remove_q, s.name)) { act("group/forget", g, then = Screen.Home) }
        }
    }

    private fun clone(s: Screen.Clone) {
        val url = c.field(R.string.project_url, s.url, InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        val name = c.field(R.string.project_name, s.name)
        c.button(R.string.do_clone, true) {
            val n = name.text.toString().trim().ifEmpty { url.text.toString().trim().trimEnd('/').substringAfterLast('/') }
            api.post("clone", "group" to n, "url" to url.text.toString().trim(), failed = { fail(it) }) { app.show(Screen.Repo(n)) }
        }
        if (s.url.isNotEmpty()) return
        get("prefs") { a -> if (url.text.isNullOrEmpty()) url.setText((a as JSONObject).optString("clone_base")) }
        c.title(str(R.string.server_projects))
        val list = part()
        get("serverprojects") { a ->
            val o = a as JSONObject
            if (o.optBoolean("sign_in")) {
                list.text(str(R.string.need_signin))
                list.button(R.string.sign_in) { app.show(Screen.Account) }
            } else if (o.optString("problem").isNotEmpty()) list.text(o.optString("problem"))
            o.optJSONArray("projects").objects().forEach { p ->
                list.button(p.optString("name")) { url.setText(p.optString("url")); name.setText(p.optString("name")) }
                if (p.optString("description").isNotEmpty()) list.text(p.optString("description"), true)
            }
        }
    }

    private fun newProject() {
        val name = c.field(R.string.project_name)
        val ask = c.check(R.string.ask_create)
        c.button(R.string.create, true) {
            val n = name.text.toString().trim()
            api.post("init", "group" to n, failed = { fail(it) }) {
                if (ask.isChecked) api.post("askcreate", "group" to n, failed = { fail(it) }) { r -> app.openOutside((r as JSONObject).optString("url")) }
                app.show(Screen.Repo(n))
            }
        }
    }

    private fun account() {
        val address = c.field(R.string.server_address, type = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        get("prefs") { a -> if (address.text.isNullOrEmpty()) address.setText((a as JSONObject).optString("clone_base")) }
        val progress = part()
        c.button(R.string.sign_in, true) {
            api.post("ssologin", body = JSONObject().put("address", address.text.toString().trim()), failed = { fail(it) }) { a ->
                follow(progress, a as JSONObject)
            }
        }
        get("ssoprogress") { a -> val o = a as JSONObject; if (o.optBoolean("active")) follow(progress, o) }
        val hosts = part()
        get("ssohosts") { a ->
            (a as? JSONArray).objects().forEach { h ->
                val host = h.optString("host")
                val state = if (h.optString("state") == "signed-out" || h.optString("state") == "expired") R.string.signed_out else R.string.signed_in
                hosts.title(host)
                hosts.text(str(state) + " " + h.optString("who"), true)
                if (state == R.string.signed_in) hosts.button(R.string.sign_out) { act("ssologout", "host" to host, then = Screen.Account) }
            }
        }
    }

    /** A sign-in waiting for the person to approve it in the browser. */
    private fun follow(box: Column, o: JSONObject) {
        box.removeAllViews()
        if (o.optBoolean("done")) return app.show(Screen.Home)
        if (o.optString("error").isNotEmpty()) {
            box.text(o.optString("error") + " " + o.optString("hint"))
            return
        }
        if (!o.optBoolean("active")) return
        box.text(str(R.string.waiting))
        if (o.optString("code").isNotEmpty()) box.title(str(R.string.code, o.optString("code")))
        box.button(R.string.open_page) { api.post("ssoopen", failed = { fail(it) }) {} }
        box.button(R.string.cancel) { api.post("ssocancel", failed = { fail(it) }) { app.show(Screen.Account) } }
        box.postDelayed({ if (current()) get("ssoprogress") { follow(box, it as JSONObject) } }, 2000)
    }

    private fun settings() {
        get("prefs") { a ->
            val o = a as JSONObject
            val p = o.optJSONObject("prefs") ?: JSONObject()
            val server = c.field(R.string.clone_server, p.optString("clone_server"), InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
            val admin = c.field(R.string.admin_url, p.optString("admin_url"), InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
            val minutes = c.field(R.string.sync_minutes, p.optInt("sync_minutes").toString(), InputType.TYPE_CLASS_NUMBER)
            val news = c.check(R.string.update_check, !p.optBoolean("no_update_check"))
            c.button(R.string.save, true) {
                // the engine replaces all its settings: send back the ones this screen does not show
                act("prefs", "clone_server" to server.text.toString().trim(), "admin_url" to admin.text.toString().trim(),
                    "sync_minutes" to minutes.text.toString(), "no_update_check" to if (news.isChecked) "0" else "1",
                    "opener" to p.optString("opener"), "work_root" to p.optString("work_root"), "fossil_path" to p.optString("fossil_path"))
            }
            val fossil = Regex("\\d+\\.\\d+").find(o.optJSONObject("fossil")?.optString("version") ?: "")?.value ?: ""
            c.text(str(R.string.about, o.optString("version"), fossil), true)
        }
    }
}
