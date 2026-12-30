package com.configmagic.app

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.text.InputType
import android.text.style.URLSpan
import android.view.Gravity
import android.view.View
import android.view.ViewGroup.LayoutParams.MATCH_PARENT
import android.view.ViewGroup.LayoutParams.WRAP_CONTENT
import android.widget.ArrayAdapter
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.Spinner
import android.widget.TextView
import com.google.android.material.button.MaterialButton
import com.google.android.material.checkbox.MaterialCheckBox
import com.google.android.material.textfield.TextInputEditText
import com.google.android.material.textfield.TextInputLayout

/**
 * The few shapes every screen is made of, stacked in one column as wide as the phone, so
 * nothing can run past the screen.
 */
/** Marks a view that is a title, for what goes to paper. */
const val HEADING = "heading"
/** Folded away on screen, still printed. */
const val FOLDED = "folded"

class Column(context: Context) : LinearLayout(context) {
    /** What a touched link does; by itself a web or mail address opens in another application. */
    var follow: (String) -> Unit = { open(context, it) }

    /** Makes the links of a text, and the addresses typed in it, answer a touch. */
    private fun linked(view: TextView, words: CharSequence) {
        val text = android.text.SpannableString(words)
        for (range in bareLinks(text)) {
            if (text.getSpans(range.first, range.last + 1, URLSpan::class.java).isEmpty()) {
                text.setSpan(URLSpan(text.substring(range)), range.first, range.last + 1, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
            }
        }
        val links = text.getSpans(0, text.length, URLSpan::class.java)
        for (link in links) {
            text.setSpan(object : android.text.style.ClickableSpan() {
                override fun onClick(widget: View) = follow(link.url)
            }, text.getSpanStart(link), text.getSpanEnd(link), android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
            text.removeSpan(link)
        }
        view.text = text
        if (links.isNotEmpty()) view.movementMethod = android.text.method.LinkMovementMethod.getInstance()
    }

    init {
        orientation = VERTICAL
        val p = dp(16)
        setPadding(p, p, p, p)
    }

    fun dp(n: Int) = (n * context.resources.displayMetrics.density).toInt()

    /** Sections as icons, each with its name under it, so many to a row. */
    fun tiles(items: List<Triple<Int, CharSequence, () -> Unit>>, across: Int = 4) {
        val touched = android.util.TypedValue()
        context.theme.resolveAttribute(android.R.attr.selectableItemBackground, touched, true)
        items.chunked(across).forEach { line ->
            val row = put(LinearLayout(context).apply { orientation = HORIZONTAL }, 4)
            line.forEach { (icon, name, action) ->
                row.addView(LinearLayout(context).apply {
                    orientation = VERTICAL
                    gravity = Gravity.CENTER_HORIZONTAL
                    minimumHeight = dp(72)
                    setPadding(dp(2), dp(10), dp(2), dp(6))
                    setBackgroundResource(touched.resourceId)
                    contentDescription = name
                    setOnClickListener { action() }
                    addView(ImageView(context).apply { setImageResource(icon) })
                    addView(TextView(context).apply {
                        text = name
                        textSize = 11f
                        gravity = Gravity.CENTER
                        maxLines = 2
                        hyphenationFrequency = android.text.Layout.HYPHENATION_FREQUENCY_NORMAL
                    })
                }, LayoutParams(0, WRAP_CONTENT, 1f))
            }
            // a short last line keeps the columns of the others
            repeat(across - line.size) { row.addView(View(context), LayoutParams(0, 1, 1f)) }
        }
    }

    private fun <T : View> put(v: T, top: Int = 8): T {
        addView(v, LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply { topMargin = dp(top) })
        return v
    }

    /** The top of a page read on its own: its kind small in the middle, what can be done with it
     *  as icons at the end, and its name large under them. */
    fun masthead(kind: CharSequence, name: CharSequence, tools: List<Triple<Int, CharSequence, () -> Unit>>) {
        val top = put(android.widget.FrameLayout(context), 0)
        top.addView(TextView(context).apply {
            text = kind
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_LabelMedium)
            alpha = 0.7f
        }, android.widget.FrameLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.CENTER))
        val row = LinearLayout(context).apply { orientation = HORIZONTAL }
        val touched = android.util.TypedValue()
        context.theme.resolveAttribute(android.R.attr.selectableItemBackgroundBorderless, touched, true)
        tools.forEach { (icon, word, action) ->
            row.addView(android.widget.ImageButton(context).apply {
                setImageResource(icon)
                setBackgroundResource(touched.resourceId)
                contentDescription = word
                tooltipText = word
                setOnClickListener { action() }
            }, LayoutParams(dp(44), dp(44)))
        }
        top.addView(row, android.widget.FrameLayout.LayoutParams(WRAP_CONTENT, WRAP_CONTENT, Gravity.END or Gravity.CENTER_VERTICAL))
        put(TextView(context).apply {
            text = name
            tag = HEADING
            gravity = Gravity.CENTER_HORIZONTAL
            setTextIsSelectable(true)
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_HeadlineMedium)
        }, 4)
    }

    fun title(text: CharSequence) = put(TextView(context).apply {
        this.text = text
        tag = HEADING
        setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_TitleMedium)
    }, 20)

    fun text(text: CharSequence, small: Boolean = false) = put(TextView(context).apply {
        setTextIsSelectable(true)
        linked(this, text)
        if (small) setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_BodySmall)
    })

    /** Fetches a picture and hands it back on the main thread, or null; none where nothing can. */
    var picture: ((String, At, (android.graphics.Bitmap?) -> Unit) -> Unit)? = null

    private fun picture(block: Block.Picture, at: At) {
        val address = block.address
        val words = "🖼 " + block.words.ifEmpty { address }
        // tapped, a picture opens as a link would
        val to = if (followable(address)) address else if (address.startsWith("data:", true) || address.contains(':')) "" else "/" + address.removePrefix("/")
        val note = text(if (to.isEmpty()) words else android.text.SpannableString(words).apply { setSpan(URLSpan(to), 0, length, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE) })
        val view = put(android.widget.ImageView(context).apply {
            adjustViewBounds = true
            contentDescription = block.words
            visibility = View.GONE
            if (to.isNotEmpty()) setOnClickListener { follow(to) }
        })
        picture?.invoke(address, at) { bitmap ->
            if (bitmap != null) {
                view.setImageBitmap(bitmap)
                view.visibility = View.VISIBLE
                note.visibility = View.GONE
            }
        }
    }

    /** A wiki page or a post: its words, and its tables as tables. */
    fun rich(source: String, mimetype: String, at: At = At()) {
        for (block in blocks(source, mimetype)) when (block) {
            is Block.Words -> text(styled(block.words))
            is Block.Table -> table(block.rows)
            is Block.Picture -> picture(block, at)
        }
    }

    /** As wide as the phone: each column has a share by what it holds, and its cells wrap. */
    private fun table(rows: List<List<Rich>>) {
        val columns = rows.maxOf { it.size }
        val share = (0 until columns).map { c ->
            Math.sqrt(rows.maxOf { it.getOrNull(c)?.text?.length ?: 0 }.toDouble()).toFloat().coerceIn(2f, 6f)
        }
        val grid = LinearLayout(context).apply { orientation = VERTICAL }
        fun line() = grid.addView(View(context).apply { setBackgroundColor(0x40808080) }, LayoutParams(MATCH_PARENT, dp(1)))
        line()
        rows.forEachIndexed { r, row ->
            if (row.isEmpty()) return@forEachIndexed // a table without a head
            val across = LinearLayout(context).apply { orientation = HORIZONTAL }
            for (c in 0 until columns) {
                across.addView(TextView(context).apply {
                    setTextIsSelectable(true)
                    linked(this, row.getOrNull(c)?.let(::styled) ?: "")
                    if (r == 0) setTypeface(typeface, android.graphics.Typeface.BOLD)
                    setPadding(dp(4), dp(6), dp(4), dp(6))
                }, LayoutParams(0, WRAP_CONTENT, share[c]))
            }
            grid.addView(across, LayoutParams(MATCH_PARENT, WRAP_CONTENT))
            line()
        }
        put(grid)
    }

    /** A line of a list: a title, what is known about it, and what tapping it does. */
    fun row(title: CharSequence, about: CharSequence = "", action: (() -> Unit)? = null) = put(LinearLayout(context).apply {
        orientation = VERTICAL
        minimumHeight = dp(48)
        gravity = Gravity.CENTER_VERTICAL
        setPadding(dp(4), dp(8), dp(4), dp(8))
        addView(TextView(context).apply {
            text = title
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_BodyLarge)
        })
        if (about.isNotEmpty()) addView(TextView(context).apply {
            text = about
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_BodySmall)
        })
        if (action != null) {
            val tap = android.util.TypedValue()
            context.theme.resolveAttribute(android.R.attr.selectableItemBackground, tap, true)
            setBackgroundResource(tap.resourceId)
            isClickable = true
            isFocusable = true
            setOnClickListener { action() }
        }
    }, 0)

    /** Makes a line of a list a project's file: its icon, and ".fossil" after its name. */
    fun file(row: LinearLayout, visibility: String = "") {
        val title = row.getChildAt(0) as TextView
        val name = title.text
        // the project's name stands between its icon and the sign of who may read it
        val sign = when (visibility) { "private" -> R.drawable.ic_vis_private; "public" -> R.drawable.ic_vis_public; "protected", "group" -> R.drawable.ic_vis_protected; else -> 0 }
        val text = android.text.SpannableString(if (sign == 0) "$name.fossil" else "$name.fossil   ")
        if (sign != 0) androidx.core.content.ContextCompat.getDrawable(title.context, sign)?.let { d ->
            d.setBounds(0, 0, dp(14), dp(14))
            text.setSpan(android.text.style.ImageSpan(d, android.text.style.ImageSpan.ALIGN_BASELINE), text.length - 1, text.length, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        }
        text.setSpan(android.text.style.ForegroundColorSpan(androidx.core.graphics.ColorUtils.setAlphaComponent(title.currentTextColor, 150)), name.length, name.length + ".fossil".length, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        title.text = text
        // the page takes the colour of who may read the project
        val icon = when (visibility) { "private" -> R.drawable.ic_fossil_private; "public" -> R.drawable.ic_fossil_public; "protected", "group" -> R.drawable.ic_fossil_protected; else -> R.drawable.ic_fossil }
        title.setCompoundDrawablesRelativeWithIntrinsicBounds(icon, 0, 0, 0)
        title.compoundDrawablePadding = dp(10)
    }

    /** Shades every other line of a list: [at] is the line's place in it, from 0. */
    fun striped(row: View, at: Int) {
        row.setPadding(dp(12), dp(8), dp(12), dp(8))
        if (at % 2 != 0) return
        row.foreground = row.background // what answers a touch stays on top of the shade
        row.setBackgroundColor(androidx.core.graphics.ColorUtils.blendARGB(
            context.getColor(R.color.card), context.getColor(R.color.accent), 0.08f))
    }

    /** A path as links, wrapping on a narrow phone; the last name is where one is. */
    fun crumbs(names: List<String>, go: (Int) -> Unit) = put(TextView(context).apply {
        val path = android.text.SpannableStringBuilder()
        names.forEachIndexed { i, name ->
            if (i > 0) path.append("  /  ")
            val from = path.length
            path.append(name)
            val span: Any = if (i == names.lastIndex) android.text.style.StyleSpan(android.graphics.Typeface.BOLD)
            else object : android.text.style.ClickableSpan() {
                override fun onClick(widget: View) = go(i)
            }
            path.setSpan(span, from, path.length, android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        }
        setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_BodyLarge)
        text = path
        movementMethod = android.text.method.LinkMovementMethod.getInstance()
        // room for a finger between two lines of a long path
        setLineSpacing(dp(10).toFloat(), 1f)
        setPadding(dp(4), dp(8), dp(4), dp(8))
    }, 0)

    fun mono(text: CharSequence) = text(text, true).apply { typeface = android.graphics.Typeface.MONOSPACE }

    fun button(text: Int, main: Boolean = false, action: () -> Unit) = button(context.getString(text), main, action)

    fun button(text: CharSequence, main: Boolean = false, action: () -> Unit): MaterialButton {
        val style = if (main) com.google.android.material.R.attr.materialButtonStyle
        else com.google.android.material.R.attr.materialButtonOutlinedStyle
        return put(MaterialButton(context, null, style).apply {
            this.text = text
            isAllCaps = false
            setOnClickListener { action() }
        }, 4)
    }

    fun field(hint: Int, value: String = "", type: Int = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS): TextInputEditText {
        val box = TextInputLayout(context)
        box.hint = context.getString(hint)
        val edit = TextInputEditText(box.context)
        edit.inputType = type
        // a box for several lines shows several from the start
        if (type and InputType.TYPE_TEXT_FLAG_MULTI_LINE != 0) {
            edit.minLines = 4
            edit.gravity = android.view.Gravity.TOP or android.view.Gravity.START
        }
        edit.setText(value)
        box.addView(edit)
        put(box)
        return edit
    }

    fun check(text: Int, on: Boolean = false) = put(MaterialCheckBox(context).apply { setText(text); isChecked = on })

    fun choice(items: List<String>, selected: Int = 0) = put(Spinner(context).apply {
        adapter = ArrayAdapter(context, android.R.layout.simple_spinner_dropdown_item, items)
        if (selected >= 0 && selected < items.size) setSelection(selected)
        minimumHeight = dp(48)
    })

    fun animals() = put(Animals(context), 24)

    /** One of them at the foot of a screen, at its far end: the cat by the projects, the mouse
     * where one asks, the dog by the administration. A touch opens its page. */
    fun animal(picture: Int) {
        val view = ImageView(context).apply {
            setImageResource(picture)
            alpha = .75f
            contentDescription = context.getString(R.string.help)
            setOnClickListener { help(context, picture) }
        }
        addView(view, LayoutParams(dp(44), dp(34)).apply { topMargin = dp(20); gravity = Gravity.END })
    }

    /**
     * Index cards: the tabs stick out of one card, and the open one is part of it. Gives the card,
     * to be filled like any column.
     */
    fun cards(tabs: List<String>, selected: Int, folders: Boolean = false, choose: (Int) -> Unit): Column {
        val round = dp(14).toFloat()
        val accent = context.getColor(R.color.accent)
        val paper = context.getColor(R.color.card)
        fun shape(color: Int, top: Boolean) = android.graphics.drawable.GradientDrawable().apply {
            setColor(color)
            cornerRadii = if (top) floatArrayOf(round, round, round, round, 0f, 0f, 0f, 0f)
            else floatArrayOf(0f, 0f, 0f, 0f, round, round, round, round)
        }
        val faded = androidx.core.graphics.ColorUtils.blendARGB(paper, accent, 0.24f)
        val row = LinearLayout(context).apply { orientation = HORIZONTAL; gravity = Gravity.BOTTOM }
        tabs.forEachIndexed { i, name ->
            row.addView(TextView(context).apply {
                text = name
                gravity = Gravity.CENTER
                isSelected = i == selected
                if (folders) {
                    // each kind is a folder, the open one shown open
                    val folder = context.getDrawable(if (i == selected) R.drawable.ic_folder_open else R.drawable.ic_folder)!!.mutate()
                    folder.setTintList(android.content.res.ColorStateList.valueOf(if (i == selected) accent else currentTextColor))
                    setCompoundDrawablesRelativeWithIntrinsicBounds(null, folder, null, null)
                    setPadding(0, dp(6), 0, dp(4))
                }
                setTypeface(typeface, android.graphics.Typeface.BOLD)
                if (i == selected) setTextColor(accent)
                background = shape(if (i == selected) paper else faded, true)
                minHeight = dp(if (i == selected) 52 else 44)
                isClickable = true
                isFocusable = true
                setOnClickListener { choose(i) }
            }, LayoutParams(0, WRAP_CONTENT, 1f).apply { marginEnd = if (i < tabs.lastIndex) dp(3) else 0 })
        }
        put(row, 16)
        val card = Column(context).apply { background = shape(paper, false); elevation = dp(3).toFloat() }
        put(card, 0)
        return card
    }

    /** Short buttons side by side, going to the next line when the row is full. */
    fun chips(names: List<String>, drop: ((Int) -> Unit)? = null, choose: (Int) -> Unit) = put(com.google.android.material.chip.ChipGroup(context).apply {
        names.forEachIndexed { i, name ->
            addView(com.google.android.material.chip.Chip(context).apply {
                text = name
                setOnClickListener { choose(i) }
                if (drop != null) {
                    isCloseIconVisible = true
                    closeIconContentDescription = context.getString(R.string.recent_drop) + ": " + name
                    setOnCloseIconClickListener { drop(i) }
                }
            })
        }
    })

    fun splash() {
        animals()
        put(TextView(context).apply {
            setText(R.string.pitch)
            setTypeface(typeface, android.graphics.Typeface.ITALIC)
            gravity = Gravity.CENTER_HORIZONTAL
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_HeadlineSmall)
            setTextColor(context.getColor(R.color.accent))
        }, 12)
        text(context.getString(R.string.pitch_text)).gravity = Gravity.CENTER_HORIZONTAL
    }
}

/** A web or mail address, in whatever the phone opens it with. */
fun open(context: Context, address: String) {
    val full = if (address.startsWith("www.", true)) "https://$address" else address
    if (!followable(full) || full.startsWith("/")) return
    try {
        // as a browser would: only programs that accept links from web pages are started
        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(full)).addCategory(Intent.CATEGORY_BROWSABLE))
    } catch (e: ActivityNotFoundException) {
        // no application for it
    }
}
