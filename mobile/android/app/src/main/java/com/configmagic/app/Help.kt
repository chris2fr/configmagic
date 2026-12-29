package com.configmagic.app

import android.content.Context
import com.google.android.material.dialog.MaterialAlertDialogBuilder

/** The short page an animal opens (internal/help/pages, the same as on the web). */
fun help(context: Context, picture: Int) {
    val name = when (picture) {
        R.drawable.animal_cat -> "cat"
        R.drawable.animal_mouse -> "mouse"
        R.drawable.animal_dog -> "dog"
        else -> "ladybug"
    }
    val language = context.resources.configuration.locales[0].language
    fun read(l: String) = runCatching { context.assets.open("$l/$name.md").bufferedReader().use { it.readText() } }.getOrNull()
    val text = read(language) ?: read("en") ?: return
    MaterialAlertDialogBuilder(context)
        .setIcon(picture)
        .setTitle(text.lineSequence().first().removePrefix("# "))
        .setMessage(markup(text.substringAfter('\n').trim(), "text/x-markdown"))
        .setPositiveButton(android.R.string.ok, null)
        .show()
}
