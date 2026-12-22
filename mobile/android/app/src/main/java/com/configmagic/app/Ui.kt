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
