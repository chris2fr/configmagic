package com.configmagic.app

import android.os.Handler
import android.os.Looper
import org.json.JSONException
import org.json.JSONObject
import org.json.JSONTokener
import java.io.IOException
import java.net.HttpURLConnection
import java.net.Proxy
import java.net.URL
import java.net.URLEncoder
import java.util.concurrent.Executors

/**
 * The calls the desktop interface makes (web/index.html), made natively: same paths, same
 * parameters. Answers and errors come back on the main thread.
 */
class Api(address: String) {
    private val base = address.substringBefore("/?")
    private val token = address.substringAfter("?t=")
    private val main = Handler(Looper.getMainLooper())
    private val pool = Executors.newCachedThreadPool()

    fun get(path: String, vararg params: Pair<String, String>, failed: (String) -> Unit, done: (Any?) -> Unit) =
        send(path, params, false, null, failed, done)

    fun post(path: String, vararg params: Pair<String, String>, body: JSONObject? = null, failed: (String) -> Unit, done: (Any?) -> Unit) =
        send(path, params, true, body, failed, done)

    private fun send(path: String, params: Array<out Pair<String, String>>, post: Boolean, body: JSONObject?,
                     failed: (String) -> Unit, done: (Any?) -> Unit) {
        val query = params.joinToString("&") { it.first + "=" + URLEncoder.encode(it.second, "UTF-8") }
        pool.execute {
            var error: String? = null
            var answer: Any? = null
            try {
                val c = URL("$base/api/$path?$query").openConnection(Proxy.NO_PROXY) as HttpURLConnection
                c.setRequestProperty("Cookie", "cm=$token")
                if (post) {
                    c.requestMethod = "POST"
                    c.setRequestProperty("X-Requested-With", "configmagic")
                    c.doOutput = true
                    if (body != null) c.setRequestProperty("Content-Type", "application/json")
                    c.outputStream.use { it.write(body?.toString()?.toByteArray() ?: ByteArray(0)) }
                }
                val ok = c.responseCode < 400
                val text = (if (ok) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: ""
                answer = JSONTokener(text).nextValue()
                if (!ok) error = (answer as? JSONObject)?.optString("error")?.ifEmpty { null } ?: text
            } catch (e: IOException) {
                error = e.message ?: e.toString()
            } catch (e: JSONException) {
                error = e.message ?: e.toString()
            }
            main.post { error?.let(failed) ?: done(answer) }
        }
    }
}
