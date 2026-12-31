package com.configmagic.app

import app.keemobile.kotpass.cryptography.EncryptedValue
import app.keemobile.kotpass.database.Credentials
import app.keemobile.kotpass.database.KeePassDatabase
import app.keemobile.kotpass.database.decode
import app.keemobile.kotpass.database.encode
import app.keemobile.kotpass.database.modifiers.modifyContent
import app.keemobile.kotpass.models.Entry
import app.keemobile.kotpass.models.EntryFields
import app.keemobile.kotpass.models.EntryValue
import app.keemobile.kotpass.models.Group
import app.keemobile.kotpass.models.TimeData
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.time.Instant
import java.time.temporal.ChronoUnit
import java.util.UUID

/**
 * Reading and writing the entries of a KeePass file (.kdbx), from bytes to bytes: where the
 * bytes are kept is the caller's matter. No merging. Nothing here is Android's.
 */
object VaultFile {
    /** An entry. In a list the password and the notes are left empty. */
    data class Item(
        val id: String, val group: String, val title: String, val user: String, val url: String,
        val binned: Boolean, val password: String = "", val notes: String = "", val stamp: String = "",
        val other: List<String> = emptyList(),
    )

    class Wrong(message: String) : Exception(message)

    private val basic = setOf("Title", "UserName", "Password", "URL", "Notes")

    private fun decode(bytes: ByteArray, password: String): KeePassDatabase = try {
        KeePassDatabase.decode(ByteArrayInputStream(bytes), Credentials.from(EncryptedValue.fromString(password)))
    } catch (e: Exception) {
        throw Wrong("password")
    }

    private fun walk(db: KeePassDatabase, found: (Entry, String, Boolean) -> Unit) {
        val bin = db.content.meta.recycleBinUuid
        fun into(g: Group, path: String, binned: Boolean) {
            g.entries.forEach { found(it, path, binned) }
            g.groups.forEach { into(it, if (path.isEmpty()) it.name else "$path/${it.name}", binned || it.uuid == bin) }
        }
        into(db.content.group, "", false)
    }

    private fun all(db: KeePassDatabase): List<Item> {
        val out = mutableListOf<Item>()
        walk(db) { e, group, binned ->
            fun f(key: String) = e.fields[key]?.content.orEmpty()
            out.add(
                Item(
                    e.uuid.toString(), group, f("Title"), f("UserName"), f("URL"), binned, f("Password"), f("Notes"),
                    e.times?.lastModificationTime?.toString().orEmpty(),
                    e.fields.keys.filter { it !in basic } + e.binaries.map { it.name },
                )
            )
        }
        return out.sortedBy { it.id }
    }

    /** The entries, by group then title, the recycle bin's last. */
    fun list(bytes: ByteArray, password: String): List<Item> = all(decode(bytes, password))
        .map { it.copy(password = "", notes = "") }
        .sortedWith(compareBy<Item> { it.binned }.thenBy { it.group }.thenBy { it.title.lowercase() })

    fun read(bytes: ByteArray, password: String, id: String): Item =
        all(decode(bytes, password)).firstOrNull { it.id == id } ?: throw Wrong("gone")

    private fun now() = Instant.now().truncatedTo(ChronoUnit.SECONDS)

    private fun times() = now().let { TimeData(it, it, it, it, it, false, 0) }

    private fun secret(v: String) = EntryValue.Encrypted(EncryptedValue.fromString(v))

    private fun fields(of: EntryFields, e: Item) = of +
        ("Title" to EntryValue.Plain(e.title)) + ("UserName" to EntryValue.Plain(e.user)) +
        ("Password" to secret(e.password)) + ("URL" to EntryValue.Plain(e.url)) + ("Notes" to EntryValue.Plain(e.notes))

    private fun changed(g: Group, id: UUID, to: (Entry) -> Entry): Group =
        g.copy(entries = g.entries.map { if (it.uuid == id) to(it) else it }, groups = g.groups.map { changed(it, id, to) })

    private fun without(g: Group, id: UUID): Group =
        g.copy(entries = g.entries.filter { it.uuid != id }, groups = g.groups.map { without(it, id) })

    /** [at] with [entry] in the group of that path, made where it is missing. */
    private fun added(at: Group, path: List<String>, entry: Entry): Group {
        if (path.isEmpty()) return at.copy(entries = at.entries + entry)
        val name = path.first()
        val i = at.groups.indexOfFirst { it.name == name }
        val inner = if (i < 0) Group(uuid = UUID.randomUUID(), name = name, times = times()) else at.groups[i]
        val done = added(inner, path.drop(1), entry)
        return at.copy(groups = if (i < 0) at.groups + done else at.groups.mapIndexed { n, g -> if (n == i) done else g })
    }

    /** Adds an entry (no id) or changes one, whose earlier state goes to its history. */
    fun save(bytes: ByteArray, password: String, e: Item): ByteArray {
        val db = decode(bytes, password)
        if (e.id.isEmpty()) {
            val entry = Entry(uuid = UUID.randomUUID(), times = times(), fields = fields(EntryFields.of(), e))
            val path = e.group.split("/").map { it.trim() }.filter { it.isNotEmpty() }
            return written(db.modifyContent { copy(group = added(group, path, entry)) }, password)
        }
        val was = all(db).firstOrNull { it.id == e.id } ?: throw Wrong("gone")
        if (was.stamp != e.stamp) throw Wrong("stale")
        return written(db.modifyContent {
            copy(group = changed(group, UUID.fromString(e.id)) { old ->
                old.copy(
                    fields = fields(old.fields, e),
                    history = old.history + old.copy(history = emptyList()),
                    times = (old.times ?: times()).copy(lastModificationTime = now()),
                )
            })
        }, password)
    }

    /** Moves an entry to the recycle bin. Nothing is deleted for good here. */
    fun remove(bytes: ByteArray, password: String, id: String): ByteArray {
        val db = decode(bytes, password)
        val was = all(db).firstOrNull { it.id == id } ?: throw Wrong("gone")
        if (was.binned) throw Wrong("binned")
        var entry: Entry? = null
        walk(db) { e, _, _ -> if (e.uuid.toString() == id) entry = e }
        val moved = entry!!.let { it.copy(times = (it.times ?: times()).copy(locationChanged = now())) }
        return written(db.modifyContent {
            val rest = without(group, moved.uuid)
            val bin = rest.groups.indexOfFirst { it.uuid == meta.recycleBinUuid }
            if (bin >= 0) {
                copy(group = rest.copy(groups = rest.groups.mapIndexed { n, g -> if (n == bin) g.copy(entries = g.entries + moved) else g }))
            } else {
                val made = Group(uuid = UUID.randomUUID(), name = "Recycle Bin", times = times(), entries = listOf(moved))
                copy(group = rest.copy(groups = rest.groups + made), meta = meta.copy(recycleBinEnabled = true, recycleBinUuid = made.uuid))
            }
        }, password)
    }

    /** The file, only if what was written reads back with every entry as intended. */
    private fun written(db: KeePassDatabase, password: String): ByteArray {
        val out = ByteArrayOutputStream()
        db.encode(out)
        val bytes = out.toByteArray()
        if (all(decode(bytes, password)) != all(db)) throw Wrong("check")
        return bytes
    }
}
