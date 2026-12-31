package com.configmagic.app

import android.util.Base64
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.security.MessageDigest

/** The unversioned file that is a project's KeePass vault (see design/vault.md). */
const val VAULT = "vault.kdbx"

/**
 * A project's vault as changed on this phone: a copy in the app's own files, and the content it
 * was last the same as on the server. Nothing is sent but by [send].
 */
class ProjectVault(files: File, private val api: AdminApi, private val project: String, server: String) {
    private val folder = File(files, "vaults")
    private val name = hex(MessageDigest.getInstance("SHA-256").digest("$server\n$project".toByteArray())).take(32)
    val copy = File(folder, "$name.kdbx")
    private val base = File(folder, "$name.base")

    private fun hex(b: ByteArray) = b.joinToString("") { "%02x".format(it) }
    private fun sum(b: ByteArray) = hex(MessageDigest.getInstance("SHA-256").digest(b))

    /** Changed here and not sent. */
    fun unsent() = copy.exists() && sum(copy.readBytes()) != (if (base.exists()) base.readText() else "")

    private fun fromServer(): ByteArray {
        folder.mkdirs()
        val to = File(folder, "$name.server")
        try {
            api.downloadFile(project, VAULT, to)
            return to.readBytes()
        } finally {
            to.delete()
        }
    }

    /** Before opening: the server's copy, unless a change waits here. */
    @Throws(IOException::class)
    fun fetch() {
        if (unsent()) return
        val b = fromServer()
        copy.writeBytes(b)
        base.writeText(sum(b))
    }

    /** Whether the server calls this person the project's administrator. */
    @Throws(IOException::class)
    fun admin(): Boolean = api.repo("home", project).optJSONObject("can")?.optBoolean("admin") == true

    fun load(): ByteArray = copy.readBytes()

    fun store(old: ByteArray, new: ByteArray) {
        if (!copy.readBytes().contentEquals(old)) throw VaultFile.Wrong("stale")
        val next = File(folder, "$name.next")
        next.writeBytes(new)
        if (!next.renameTo(copy)) throw IOException("rename")
    }

    fun discard() {
        copy.delete()
        base.delete()
    }

    /** Someone else changed the server's copy since it was read here: there is no merging. */
    class Changed : IOException("changed")

    /** A server's lock is held, the server's copy checked, the vault sent and read back. */
    @Throws(IOException::class)
    fun send(): Boolean {
        var lock: String? = null
        try {
            lock = try {
                api.post("/api/vault/lock", JSONObject().put("project", project)).optString("id").ifEmpty { throw IOException("no lock") }
            } catch (e: AdminApi.Refused) {
                if (e.missing) null else throw e // an older Hub has no locks
            }
            val mine = copy.readBytes()
            val theirs = sum(fromServer())
            if (theirs != sum(mine)) {
                if (theirs != base.readText()) throw Changed()
                api.post("/api/repo/uv/add", JSONObject().put("project", project).put("name", VAULT).put("data", Base64.encodeToString(mine, Base64.NO_WRAP)))
                if (sum(fromServer()) != sum(mine)) throw IOException("check")
            }
            base.writeText(sum(mine))
            return lock != null
        } finally {
            lock?.let {
                try {
                    api.post("/api/vault/unlock", JSONObject().put("project", project).put("id", it))
                } catch (e: IOException) {
                    // it ends by itself
                }
            }
        }
    }
}
