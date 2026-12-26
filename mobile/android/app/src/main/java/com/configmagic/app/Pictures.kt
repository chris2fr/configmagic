package com.configmagic.app

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.util.Base64
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLDecoder

/** The page a picture is written in: a ticket's files or a file's folder are where a bare name is looked for. */
data class At(val ref: String? = null, val dir: String = "")

/** Where the bytes of a picture are. */
sealed class Source {
    data class Web(val address: String) : Source()
    data class Inline(val base64: String) : Source()
    data class Download(val name: String) : Source()
    data class InCode(val ref: String, val name: String) : Source()
    data class Attached(val ticket: String, val name: String) : Source()
}

private val kinds = setOf("png", "jpg", "jpeg", "gif", "webp", "bmp", "avif") // the phone draws no SVG

/**
 * Where to fetch a picture from: the web, the page itself, or one of the project's own files
 * (which takes the person's sign-in). Null: it cannot be shown, and stays a link.
 */
fun pictureSource(address: String, site: String, at: At): Source? {
    var a = address
    val own = site.trimEnd('/')
    if (own.isNotEmpty() && a.startsWith("$own/")) a = a.removePrefix(own)
    Regex("^data:image/(png|jpeg|gif|webp);base64,(.+)$", RegexOption.IGNORE_CASE).find(a)?.let { return Source.Inline(it.groupValues[2]) }
    if (a.startsWith("https://", true)) return Source.Web(a)
    if (Regex("^([a-z][a-z0-9+.-]*:|//|#)", RegexOption.IGNORE_CASE).containsMatchIn(a)) return null
    val raw = a.substringBefore('?').substringBefore('#')
    val path = try { URLDecoder.decode(raw.replace("+", "%2B"), "UTF-8") } catch (e: IllegalArgumentException) { raw }
    fun drawn(name: String) = name.substringAfterLast('.').lowercase() in kinds && ".." !in name.split('/')
    if (path.startsWith("/uv/")) return path.removePrefix("/uv/").takeIf(::drawn)?.let { Source.Download(it) }
    Regex("^/doc/([^/]+)/(.+)$").find(path)?.let { m ->
        val (ref, name) = m.destructured
        return if (drawn(name)) Source.InCode(if (ref in listOf("tip", "ckout", "trunk")) "trunk" else ref, name) else null
    }
    if (path.startsWith("/")) return null
    val name = at.dir + path.removePrefix("./")
    if (!drawn(name)) return null
    return when {
        at.ref == null -> Source.Download(name)
        at.ref.startsWith(":ticket:") -> Source.Attached(at.ref.removePrefix(":ticket:"), name)
        else -> Source.InCode(at.ref.ifEmpty { "trunk" }, name)
    }
}

private const val LARGEST = 10L * 1024 * 1024

/** A picture elsewhere on the web: asked for with no cookie, so the site does not learn who reads. */
fun fetchWeb(address: String, into: File) {
    val c = URL(address).openConnection() as HttpURLConnection
    try {
        c.connectTimeout = 15000
        c.readTimeout = 30000
        c.setRequestProperty("User-Agent", "ConfigMagic-Android")
        if (c.responseCode != 200) throw java.io.IOException("HTTP ${c.responseCode}")
        c.inputStream.use { input ->
            into.outputStream().use { out ->
                val buffer = ByteArray(16 * 1024)
                var total = 0L
                while (true) {
                    val n = input.read(buffer)
                    if (n < 0) break
                    total += n
                    if (total > LARGEST) throw java.io.IOException("too big")
                    out.write(buffer, 0, n)
                }
            }
        }
    } finally {
        c.disconnect()
    }
}

/** A picture's bytes drawn no larger than a phone needs; null when they are none. */
fun drawn(file: File): Bitmap? {
    if (file.length() == 0L || file.length() > LARGEST) return null
    val size = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeFile(file.path, size)
    if (size.outWidth <= 0) return null
    var sample = 1
    while (size.outWidth / sample > 1600 || size.outHeight / sample > 2400) sample *= 2
    return BitmapFactory.decodeFile(file.path, BitmapFactory.Options().apply { inSampleSize = sample })
}

fun inlineBytes(base64: String): ByteArray = Base64.decode(base64, Base64.DEFAULT)
