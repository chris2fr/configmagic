package com.configmagic.app

import android.webkit.CookieManager
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL

/** One HTTP exchange; replaced in tests. */
typealias Send = (method: String, address: String, body: String?) -> Pair<Int, String>

/** One file from the server into a file of the app; the HTTP status. Replaced in tests. */
typealias Fetch = (address: String, into: File) -> Int

/**
 * The administration server's own API, the one its web page uses (configmagic-server), with the
 * cookies the person's sign-in left in the app. It decides who may do what; nothing is decided
 * here. Called off the main thread.
 */
class AdminApi(private val base: String, private val send: Send = ::overHttps, private val fetch: Fetch = ::fetchHttps) {

    /** missing: a server too old to know the request (it answers 404 with no JSON). */
    class Refused(message: String, val signIn: Boolean, val missing: Boolean = false) : IOException(message)

    /** GET /api/repo/<what> of one project. */
    fun repo(what: String, project: String, vararg params: Pair<String, String>): JSONObject {
        val more = params.joinToString("") { "&" + it.first + "=" + java.net.URLEncoder.encode(it.second, "UTF-8") }
        val query = "?project=" + java.net.URLEncoder.encode(project, "UTF-8") + more
        return answer(send("GET", base.trimEnd('/') + "/api/repo/" + what + query, null))
    }

    /** One file of a project, as it is on a branch or tag. */
    fun download(project: String, ref: String, name: String, into: File) =
        keep("download?project=" + q(project) + "&ref=" + q(ref) + "&name=" + q(name), into)

    /** One of a project's downloads (Fossil's unversioned files). */
    fun downloadFile(project: String, name: String, into: File) = keep("uv/file?project=" + q(project) + "&name=" + q(name), into)

    /** A file attached to a ticket. */
    fun ticketFile(project: String, id: String, name: String, into: File) =
        keep("ticket/file?project=" + q(project) + "&id=" + q(id) + "&name=" + q(name), into)

    private fun q(v: String) = java.net.URLEncoder.encode(v, "UTF-8")

    private fun keep(request: String, into: File) {
        val code = fetch(base.trimEnd('/') + "/api/repo/" + request, into)
        // what a refusal says is in the file: it is read like any other answer, then thrown away
        if (code != 200) {
            val said = if (into.length() in 1..10_000) into.readText() else ""
            into.delete()
            answer(code to said)
            throw Refused("HTTP $code", false)
        }
    }

    fun get(path: String, project: String? = null): JSONObject {
        val query = if (project == null) "" else "?project=" + java.net.URLEncoder.encode(project, "UTF-8")
        return answer(send("GET", base.trimEnd('/') + path + query, null))
    }

    fun post(path: String, body: JSONObject): JSONObject = answer(send("POST", base.trimEnd('/') + path, body.toString()))

    private fun answer(a: Pair<Int, String>): JSONObject {
        val (code, text) = a
        val json = try { JSONObject(text) } catch (e: org.json.JSONException) { null }
        if (code == 200 && json != null) return json
        // a redirection or a page where JSON was expected is the sign-in gate
        val signIn = code in 300..399 || code == 401 || (code == 200 && json == null)
        throw Refused(json?.optString("error")?.ifEmpty { null } ?: "HTTP $code", signIn, code == 404 && json == null)
    }
}

private fun overHttps(method: String, address: String, body: String?): Pair<Int, String> {
    if (plainHttps(address) == null) throw IOException("not an https address")
    val c = URL(address).openConnection() as HttpURLConnection
    try {
        c.instanceFollowRedirects = false
        c.connectTimeout = 15000
        c.readTimeout = 60000 // applying a skin takes a while
        c.requestMethod = method
        c.setRequestProperty("Accept", "application/json")
        c.setRequestProperty("User-Agent", "ConfigMagic-Android")
        CookieManager.getInstance().getCookie(address)?.let { c.setRequestProperty("Cookie", it) }
        if (body != null) {
            c.doOutput = true
            c.setRequestProperty("Content-Type", "application/json")
            c.setRequestProperty("X-Requested-With", "configmagic") // the server refuses a change without it
            c.outputStream.use { it.write(body.toByteArray()) }
        }
        val code = c.responseCode
        val stream = if (code < 400) c.inputStream else c.errorStream
        val text = stream?.use { it.readBytes().toString(Charsets.UTF_8) } ?: ""
        return code to text
    } finally {
        c.disconnect()
    }
}

private fun fetchHttps(address: String, into: File): Int {
    if (plainHttps(address) == null) throw IOException("not an https address")
    val c = URL(address).openConnection() as HttpURLConnection
    try {
        c.instanceFollowRedirects = false
        c.connectTimeout = 15000
        c.readTimeout = 60000
        c.setRequestProperty("User-Agent", "ConfigMagic-Android")
        CookieManager.getInstance().getCookie(address)?.let { c.setRequestProperty("Cookie", it) }
        val code = c.responseCode
        val stream = if (code < 400) c.inputStream else c.errorStream
        into.outputStream().use { out -> stream?.use { it.copyTo(out) } }
        return code
    } finally {
        c.disconnect()
    }
}
