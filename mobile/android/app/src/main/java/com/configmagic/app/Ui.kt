package com.configmagic.app

import android.content.Context
import android.text.InputType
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
class Column(context: Context) : LinearLayout(context) {
    init {
        orientation = VERTICAL
        val p = dp(16)
        setPadding(p, p, p, p)
    }

    fun dp(n: Int) = (n * context.resources.displayMetrics.density).toInt()

    private fun <T : View> put(v: T, top: Int = 8): T {
        addView(v, LayoutParams(MATCH_PARENT, WRAP_CONTENT).apply { topMargin = dp(top) })
        return v
    }

    fun title(text: CharSequence) = put(TextView(context).apply {
        this.text = text
        setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_TitleMedium)
    }, 20)

    fun text(text: CharSequence, small: Boolean = false) = put(TextView(context).apply {
        this.text = text
        setTextIsSelectable(true)
        if (small) setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_BodySmall)
    })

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

    fun animals() = put(ImageView(context).apply {
        setImageResource(R.drawable.animals)
        adjustViewBounds = true
        maxHeight = dp(160)
        contentDescription = null
    }, 24)

    fun splash() {
        animals()
        put(TextView(context).apply {
            setText(R.string.pitch)
            gravity = Gravity.CENTER_HORIZONTAL
            setTextAppearance(com.google.android.material.R.style.TextAppearance_Material3_HeadlineSmall)
            setTextColor(context.getColor(R.color.accent))
        }, 12)
        text(context.getString(R.string.pitch_text)).gravity = Gravity.CENTER_HORIZONTAL
    }
}
