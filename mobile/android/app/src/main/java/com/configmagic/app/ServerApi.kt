package com.configmagic.app

import android.webkit.CookieManager
import org.json.JSONArray
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL

/**
 * What the home screen (assets/chooser.html) asks of the servers. It is read only, over https,
 * with the cookies the person's sign-in left in the app: a redirection, 401 or 403 means
 * "sign in first". Called off the main thread.
 */
object ServerApi {
    private const val DEFAULT_HUB = "https://configmagic.com/f/"

    private val FORMER_HUB = Regex("^(https://)?hub\\.configmagic\\.com(?=/|$)", RegexOption.IGNORE_CASE)
    private val FORMER_FOSSIL = Regex("^(https://)?fossil\\.configmagic\\.com/?$", RegexOption.IGNORE_CASE)

    /** A saved address of ConfigMagic's server under a name it had before, as it is today. */
    fun today(address: String): String =
        if (FORMER_FOSSIL.matches(address)) DEFAULT_HUB
        else FORMER_HUB.replace(address) { it.groupValues[1] + "configmagic.com" }
    private const val OWN_ADMIN = "https://configmagic.com/admin"
    private const val OWN_REQUEST = "https://configmagic.com/admin/permissions"
    private const val LATEST = "https://api.github.com/repos/chris2fr/configmagic/releases/latest"

    private class Answer(val code: Int, val type: String, val body: String) {
        val signIn get() = code in 300..399 || code == 401 || code == 403
        fun json(): JSONObject? = if (code == 200) try { JSONObject(body) } catch (e: org.json.JSONException) { null } else null
    }

    private fun get(address: String, cookies: Boolean = true): Answer {
        if (plainHttps(address) == null) throw IOException("not an https address")
        val c = URL(address).openConnection() as HttpURLConnection
        try {
            c.instanceFollowRedirects = false
            c.connectTimeout = 15000
            c.readTimeout = 20000
            c.setRequestProperty("Accept", "application/json, application/rss+xml")
            c.setRequestProperty("User-Agent", "ConfigMagic-Android")
            if (cookies) CookieManager.getInstance().getCookie(address)?.let { c.setRequestProperty("Cookie", it) }
            val code = c.responseCode
            val body = if (code == 200) c.inputStream.use { s ->
                val out = java.io.ByteArrayOutputStream()
                val buf = ByteArray(16384)
                while (out.size() < 2_000_000) {
                    val n = s.read(buf)
                    if (n < 0) break
                    out.write(buf, 0, n)
                }
                out.toString("UTF-8")
            } else ""
            return Answer(code, c.contentType ?: "", body)
        } finally {
            c.disconnect()
        }
    }

    private fun origin(address: String): String {
        val u = URL(address)
        return "https://" + u.authority
    }

    private fun ownSite(address: String) = URL(address).host.let { it == "configmagic.com" || it.endsWith(".configmagic.com") }

    /** The person's projects on the hub server, as its administration site lists them. */
    fun projects(hubAddress: String?): JSONObject {
        val hub = plainHttps(today(hubAddress?.trim().orEmpty())) ?: DEFAULT_HUB
        var admin = if (ownSite(hub)) OWN_ADMIN else origin(hub)
        var request = if (ownSite(hub)) OWN_REQUEST else ""
        try {
            get(origin(hub) + "/.well-known/configmagic").json()?.let { d ->
                plainHttps(d.optString("admin"))?.let { admin = it.trimEnd('/') }
                plainHttps(d.optString("request_access"))?.let { request = it }
            }
        } catch (e: IOException) {
            // the list below says what is wrong
        }
        val out = JSONObject().put("hub", hub).put("admin", admin).put("request", request).put("signin", "$admin/")
        return try {
            val a = get("$admin/api/projects")
            val list: JSONArray? = a.json()?.optJSONArray("projects")
            when {
                list != null -> {
                    val who = get("$admin/api/whoami").json()?.optString("email").orEmpty()
                    out.put("state", "ok").put("projects", list).put("who", who)
                }
                a.signIn -> out.put("state", "signin").put("public", publicProjects(hub) ?: JSONObject.NULL)
                else -> out.put("state", "problem").put("problem", "${URL(admin).host}: ${a.code}")
            }
        } catch (e: IOException) {
            out.put("state", "problem").put("problem", e.message ?: "network")
        }
    }

    /** What anyone may read on the hub, without signing in; null when it cannot say (an older one). */
    private fun publicProjects(hub: String): JSONArray? = try {
        get(origin(hub) + "/api/public", cookies = false).json()?.optJSONArray("projects")
    } catch (e: IOException) {
        null
    }

    /** The latest entries of one kind (ci, t, w or f) of the project at base, as Fossil's feed. */
    fun feed(base: String?, kind: String?): JSONObject {
        val address = plainHttps(base.orEmpty()) ?: return JSONObject().put("state", "problem")
        val y = if (kind in listOf("ci", "t", "w", "f")) kind else "ci"
        return try {
            val a = get(address.trimEnd('/') + "/timeline.rss?n=15&y=$y")
            when {
                a.code == 200 && "<rss" in a.body -> JSONObject().put("state", "ok").put("xml", a.body)
                a.signIn || a.code == 200 -> JSONObject().put("state", "signin")
                else -> JSONObject().put("state", "problem")
            }
        } catch (e: IOException) {
            JSONObject().put("state", "problem")
        }
    }

    /** The version of the latest release; nothing about the person is sent. */
    fun latest(current: String): JSONObject {
        val tag = try { get(LATEST, cookies = false).json()?.optString("tag_name").orEmpty() } catch (e: IOException) { "" }
        return JSONObject().put("current", current).put("latest", tag)
    }
}
