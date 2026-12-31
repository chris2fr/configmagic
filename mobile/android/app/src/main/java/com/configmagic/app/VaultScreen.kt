package com.configmagic.app

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.PersistableBundle
import android.text.InputType
import android.view.WindowManager
import android.widget.ScrollView
import android.widget.TextView
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import com.google.android.material.dialog.MaterialAlertDialogBuilder
import java.io.IOException
import java.security.SecureRandom
import kotlin.concurrent.thread

/** How long a vault stays open on the phone without a touch of its buttons. */
private const val IDLE = 5 * 60 * 1000L

/** How long write mode on a project's secrets lasts. It does not grow with use. */
private const val WRITE = 10 * 60 * 1000L

/** What an administrator reads before changing a project's secrets. */
private val HELP = listOf(
    R.string.vault_help_shared, R.string.vault_help_time, R.string.vault_help_send, R.string.vault_help_two,
    R.string.vault_help_copies, R.string.vault_help_master, R.string.vault_help_history,
)

/**
 * A vault read and written on Android's own screens: unlock, list, one entry, save, recycle.
 * Where its bytes are is [load] and [store]'s matter. The master password lives in this object
 * only, as long as the window is open. The window is kept out of screenshots.
 */
class VaultScreen(
    private val activity: AppCompatActivity,
    private val title: CharSequence,
    private val load: () -> ByteArray,
    /** Keeps the new content; the old is given so that a change made meanwhile is noticed. */
    private val store: (old: ByteArray, new: ByteArray) -> Unit,
    /** A project's secrets: read-only but in write mode. One's own vault is always writable. */
    private val shared: Boolean = false,
    /** Whether the server calls this person the project's administrator. */
    private val admin: () -> Boolean = { false },
    /** Saves a copy of the vault, still encrypted, where the person says. */
    private val saveCopy: (() -> Unit)? = null,
    private val closed: () -> Unit = {},
) {
    private var password = ""
    private var writeUntil = 0L
    private var groups = listOf<String>()
    private lateinit var dialog: AlertDialog
    private lateinit var scroll: ScrollView
    private val clock = Handler(Looper.getMainLooper())
    private val idle = Runnable { dialog.dismiss() }

    private fun s(id: Int) = activity.getString(id)

    private fun may() = !shared || android.os.SystemClock.elapsedRealtime() < writeUntil

    private fun readOnly() {
        if (!may()) throw VaultFile.Wrong("locked")
    }

    fun show() {
        scroll = ScrollView(activity)
        dialog = MaterialAlertDialogBuilder(activity).setTitle(title).setView(scroll)
            .setNegativeButton(R.string.vault_close, null).setCancelable(false).create()
        dialog.window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        dialog.setOnDismissListener {
            password = ""
            clock.removeCallbacks(idle)
            closed()
        }
        dialog.show()
        // the keyboard must be able to come up over a view set this way
        dialog.window?.clearFlags(WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or WindowManager.LayoutParams.FLAG_ALT_FOCUSABLE_IM)
        unlock()
    }

    private fun screen(fill: Column.() -> Unit) {
        touched()
        val c = Column(activity)
        c.setPadding(c.dp(20), c.dp(8), c.dp(20), c.dp(8))
        c.fill()
        scroll.removeAllViews()
        scroll.addView(c)
    }

    private fun touched() {
        clock.removeCallbacks(idle)
        clock.postDelayed(idle, IDLE)
    }

    private fun why(e: Throwable): String = when {
        e is VaultFile.Wrong -> s(
            when (e.message) {
                "password" -> R.string.vault_wrong
                "stale", "gone" -> R.string.vault_stale
                "binned" -> R.string.vault_binned
                "readonly" -> R.string.vault_readonly
                "locked" -> R.string.vault_read_only
                "admin" -> R.string.vault_admin
                else -> R.string.vault_check
            }
        )
        e is OutOfMemoryError -> s(R.string.vault_memory)
        else -> activity.getString(R.string.adm_failed, e.message ?: e.javaClass.simpleName)
    }

    /** [work] away from the screen (a vault takes a while to open), then [then] on it. */
    private fun <T> away(said: TextView, work: () -> T, then: (T) -> Unit) {
        said.text = s(R.string.vault_working)
        touched()
        thread {
            var got: Result<T>
            got = try {
                Result.success(work())
            } catch (e: Exception) {
                Result.failure(e)
            } catch (e: OutOfMemoryError) {
                Result.failure(e)
            }
            activity.runOnUiThread {
                if (!dialog.isShowing) return@runOnUiThread
                got.fold({ said.text = ""; then(it) }, { said.text = why(it) })
            }
        }
    }

    private fun unlock(): Unit = screen {
        val pw = field(R.string.vault_master, "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD)
        text(s(R.string.vault_master_note), true)
        val said = text("")
        button(R.string.vault_unlock, true) {
            val typed = pw.text.toString()
            if (typed.isEmpty()) return@button
            away(said, { VaultFile.list(load(), typed) }) { password = typed; list(it) }
        }
    }

    private fun back(): Unit = screen {
        val said = text("")
        val pw = password
        away(said, { VaultFile.list(load(), pw) }) { list(it) }
    }

    private fun list(items: List<VaultFile.Item>): Unit = screen {
        groups = items.filter { !it.binned && it.group.isNotEmpty() }.map { it.group }.distinct().sorted()
        if (shared) {
            if (may()) {
                val left = writeUntil - android.os.SystemClock.elapsedRealtime()
                val until = android.text.format.DateFormat.getTimeFormat(activity).format(java.util.Date(System.currentTimeMillis() + left))
                text(activity.getString(R.string.vault_writing, until))
                button(R.string.vault_write_stop) {
                    writeUntil = 0
                    back()
                }
            } else {
                text(s(R.string.vault_read_only))
                button(R.string.vault_write) { writeMode() }
            }
        }
        saveCopy?.let { save ->
            button(R.string.vault_save_copy) {
                touched()
                save()
            }
        }
        if (may()) button(R.string.vault_new, true) { edit(VaultFile.Item("", "", "", "", "", false)) }
        val seek = field(R.string.vault_search)
        val found = Column(activity)
        val said = text("")
        found.setPadding(0, 0, 0, 0)
        addView(found)
        fun paint() {
            found.removeAllViews()
            val q = seek.text.toString().lowercase()
            for (x in items.filter { q.isEmpty() || "${it.title} ${it.user} ${it.url} ${it.group}".lowercase().contains(q) }) {
                val beside = listOf(if (x.binned) s(R.string.vault_bin) else x.group, x.user).filter { it.isNotEmpty() }.joinToString(" · ")
                found.button(x.title.ifEmpty { s(R.string.vault_untitled) } + if (beside.isEmpty()) "" else "  ($beside)") {
                    val pw = password
                    away(said, { VaultFile.read(load(), pw, x.id) }) { edit(it) }
                }
            }
        }
        seek.addTextChangedListener(object : android.text.TextWatcher {
            override fun afterTextChanged(e: android.text.Editable?) {
                touched()
                paint()
            }

            override fun beforeTextChanged(a: CharSequence?, b: Int, c: Int, d: Int) {}
            override fun onTextChanged(a: CharSequence?, b: Int, c: Int, d: Int) {}
        })
        paint()
    }

    private fun writeMode(): Unit = screen {
        title(s(R.string.vault_write_title))
        HELP.forEach { text("• " + s(it)) }
        saveCopy?.let { save ->
            button(R.string.vault_save_copy, true) {
                touched()
                save()
            }
        }
        val kept = check(R.string.vault_kept)
        val pw = field(R.string.vault_master, "", InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD)
        val said = text("")
        button(R.string.vault_write_start) {
            val typed = pw.text.toString()
            if (!kept.isChecked || typed.isEmpty()) {
                said.text = s(R.string.vault_write_first)
                return@button
            }
            away(said, {
                if (!admin()) throw VaultFile.Wrong("admin")
                VaultFile.list(load(), typed)
            }) {
                password = typed
                writeUntil = android.os.SystemClock.elapsedRealtime() + WRITE
                list(it)
            }
        }
        button(R.string.vault_cancel) { back() }
    }

    private fun edit(x: VaultFile.Item): Unit = screen {
        val hidden = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD
        val shown = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
        val name = field(R.string.vault_title, x.title)
        val group = if (x.id.isEmpty()) field(R.string.vault_group) else null
        if (group != null) offer(group)
        val user = field(R.string.vault_user, x.user)
        val secret = field(R.string.vault_password, x.password, hidden)
        button(R.string.vault_show) { secret.inputType = if (secret.inputType == hidden) shown else hidden }
        button(R.string.vault_copy) { copy(secret.text.toString()) }
        val may = may()
        if (!may) listOfNotNull(name, user, secret).forEach { it.isFocusable = false }
        if (may) button(R.string.vault_generate) {
            // 64 letters, so that each is as likely as another
            val letters = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789-_.!?+="
            val random = SecureRandom()
            secret.setText(String(CharArray(20) { letters[random.nextInt(letters.length)] }))
        }
        val url = field(R.string.vault_url, x.url, InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_URI)
        val notes = field(R.string.vault_notes, x.notes, InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE)
        if (!may) {
            url.isFocusable = false
            notes.isFocusable = false
        }
        if (x.other.isNotEmpty()) text(activity.getString(R.string.vault_other, x.other.joinToString(", ")), true)
        val said = text("")
        if (may) button(R.string.vault_save, true) {
            if (name.text.toString().isBlank()) return@button
            val entry = x.copy(
                title = name.text.toString(), group = group?.text?.toString() ?: x.group, user = user.text.toString(),
                password = secret.text.toString(), url = url.text.toString(), notes = notes.text.toString(),
            )
            val pw = password
            away(said, {
                readOnly()
                val old = load()
                store(old, VaultFile.save(old, pw, entry))
            }) { back() }
        }
        if (may && x.id.isNotEmpty() && !x.binned) button(R.string.vault_delete) {
            MaterialAlertDialogBuilder(activity).setMessage(activity.getString(R.string.vault_delete_ask, x.title))
                .setNegativeButton(R.string.vault_cancel, null)
                .setPositiveButton(R.string.vault_delete) { _, _ ->
                    val pw = password
                    away(said, {
                        readOnly()
                        val old = load()
                        store(old, VaultFile.remove(old, pw, x.id))
                    }) { back() }
                }.show()
        }
        button(R.string.vault_cancel) { back() }
    }

    /** The groups there are, narrowed by what is typed; a new name makes a new group. */
    private fun Column.offer(field: android.widget.EditText) {
        val here = Column(activity)
        here.setPadding(0, 0, 0, 0)
        addView(here)
        fun paint() {
            here.removeAllViews()
            val typed = field.text.toString()
            groups.filter { it.contains(typed.trim(), true) && it != typed }.take(8).forEach { g -> here.button(g) { field.setText(g) } }
        }
        field.addTextChangedListener(object : android.text.TextWatcher {
            override fun afterTextChanged(e: android.text.Editable?) = paint()
            override fun beforeTextChanged(a: CharSequence?, b: Int, c: Int, d: Int) {}
            override fun onTextChanged(a: CharSequence?, b: Int, c: Int, d: Int) {}
        })
        paint()
    }

    /** To the clipboard, marked as secret, and taken off it again after half a minute. */
    private fun copy(value: String) {
        touched()
        val board = activity.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        val clip = ClipData.newPlainText("password", value)
        if (Build.VERSION.SDK_INT >= 24) clip.description.extras = PersistableBundle().apply {
            putBoolean(if (Build.VERSION.SDK_INT >= 33) ClipDescription.EXTRA_IS_SENSITIVE else "android.content.extra.IS_SENSITIVE", true)
        }
        board.setPrimaryClip(clip)
        clock.postDelayed({
            if (Build.VERSION.SDK_INT >= 28) board.clearPrimaryClip() else board.setPrimaryClip(ClipData.newPlainText("", ""))
        }, 30_000)
        android.widget.Toast.makeText(activity, R.string.vault_copied, android.widget.Toast.LENGTH_LONG).show()
    }
}
