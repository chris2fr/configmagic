package com.configmagic.app

import android.content.Context
import android.content.pm.PackageManager
import java.io.File
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest

/** Fetching the latest release's app from GitHub. Nothing about the person is sent. */
object Update {
    private const val FROM = "https://github.com/chris2fr/configmagic/releases/download"
    const val APK = "ConfigMagic-android.apk"
    private const val MOST = 100L * 1024 * 1024

    /** Only a release tag such as v1.2.3 goes into an address. */
    fun isTag(tag: String) = Regex("v?\\d+(\\.\\d+){1,3}").matches(tag)

    /** The hash SHA256SUMS.txt gives for a file, or "". */
    fun sumOf(list: String, name: String): String = list.lineSequence()
        .map { it.trim().split(Regex("\\s+")) }
        .firstOrNull { it.size == 2 && it[1].removePrefix("*") == name }
        ?.get(0)?.lowercase()?.takeIf { Regex("[0-9a-f]{64}").matches(it) } ?: ""

    /** Downloads the app of a release and checks it against the release's list of checksums. */
    fun fetch(tag: String, into: File): File {
        if (!isTag(tag)) throw IOException("not a release: $tag")
        val wanted = open("$FROM/$tag/SHA256SUMS.txt").inputStream.use { sumOf(it.readBytes().decodeToString(), APK) }
        if (wanted.isEmpty()) throw IOException("no checksum for the app in this release")
        into.mkdirs()
        val file = File(into, APK)
        val hash = MessageDigest.getInstance("SHA-256")
        var size = 0L
        open("$FROM/$tag/$APK").inputStream.use { from ->
            file.outputStream().use { out ->
                val buffer = ByteArray(65536)
                while (true) {
                    val n = from.read(buffer)
                    if (n < 0) break
                    size += n
                    if (size > MOST) throw IOException("the download is too large")
                    hash.update(buffer, 0, n)
                    out.write(buffer, 0, n)
                }
            }
        }
        if (hash.digest().joinToString("") { "%02x".format(it) } != wanted) {
            file.delete()
            throw IOException("the download does not match its checksum")
        }
        return file
    }

    private fun open(address: String): HttpURLConnection {
        val c = URL(address).openConnection() as HttpURLConnection
        c.connectTimeout = 15000
        c.readTimeout = 60000
        if (c.responseCode != 200) throw IOException("GitHub answered ${c.responseCode}")
        return c
    }

    /**
     * Android installs an app over another only when both are signed with the same key. False
     * only when the two are known to differ.
     */
    @Suppress("DEPRECATION")
    fun sameSigner(context: Context, file: File): Boolean {
        val packages = context.packageManager
        val mine = packages.getPackageInfo(context.packageName, PackageManager.GET_SIGNATURES).signatures
        val theirs = packages.getPackageArchiveInfo(file.path, PackageManager.GET_SIGNATURES)?.signatures
        if (mine == null || theirs == null) return true
        return mine.toSet() == theirs.toSet()
    }
}
