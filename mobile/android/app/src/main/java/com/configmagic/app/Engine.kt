package com.configmagic.app

import android.content.Context
import java.io.File
import java.io.IOException
import kotlin.concurrent.thread

/**
 * The one `configmagic gui` process of the app: the desktop app's engine. Android only lets an
 * app run programs it was installed with, so ConfigMagic and Fossil are packaged as native
 * libraries (build-native.sh). The screens talk to it on 127.0.0.1 (Api.kt).
 */
object Engine {
    private var process: Process? = null
    private var url: String? = null
    private var onReady: (String) -> Unit = {}
    private var onOpen: (String) -> Unit = {}
    private var onStop: (String) -> Unit = {}

    @Synchronized
    fun start(context: Context, link: String?, ready: (String) -> Unit, open: (String) -> Unit, failed: (String) -> Unit) {
        onReady = ready
        onOpen = open
        onStop = failed
        if (process?.isAlive == true) {
            url?.let(ready)
            return
        }
        url = null
        val bin = context.applicationInfo.nativeLibraryDir
        val home = context.filesDir
        val command = mutableListOf("$bin/libconfigmagic.so", "gui", "-no-open")
        if (link != null) command.add(link)
        val p = try {
            ProcessBuilder(command).directory(home).redirectErrorStream(true).apply {
                environment()["HOME"] = home.path
                environment()["CONFIGMAGIC_HOME"] = File(home, ".configmagic").path
                environment()["CONFIGMAGIC_FOSSIL"] = "$bin/libfossil.so"
                environment()["TMPDIR"] = context.cacheDir.path
                environment()["USER"] = "phone"
                environment()["SSL_CERT_DIR"] = "/system/etc/security/cacerts"
            }.start()
        } catch (e: IOException) {
            failed(e.message ?: "")
            return
        }
        process = p
        thread(isDaemon = true) {
            var last = ""
            try {
                p.inputStream.bufferedReader().forEachLine { line ->
                    when {
                        line.startsWith("ConfigMagic GUI: ") -> {
                            url = line.removePrefix("ConfigMagic GUI: ")
                            onReady(url!!)
                        }
                        line.startsWith("CONFIGMAGIC-OPEN ") -> onOpen(line.removePrefix("CONFIGMAGIC-OPEN "))
                        else -> last = line
                    }
                }
            } catch (e: IOException) {
            }
            if (process === p) onStop(last)
        }
    }

    @Synchronized
    fun stop() {
        process?.destroy()
        process = null
        url = null
    }
}
