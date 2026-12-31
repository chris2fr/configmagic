package com.configmagic.app

import java.text.Normalizer

/**
 * The plain name a file added to the unversioned files gets, the same as in the web page:
 * lowercase letters without accents, digits, - . and a single _ where there were spaces
 * (Fossil takes no spaces in these names), 64 characters at most with the extension kept.
 */
fun plainName(given: String): String {
    val plain = Normalizer.normalize(given.trim(), Normalizer.Form.NFD)
        .replace(Regex("[\\u0300-\\u036f]"), "").lowercase()
        .replace(Regex("[\\s\\u00a0]+"), "_").replace(Regex("[^a-z0-9._-]"), "").replace(Regex("_{2,}"), "_")
        .replace(Regex("^[._-]+"), "").replace(Regex("_+(?=\\.[^.]*$)"), "")
    // nothing left before the extension, as with a name in another alphabet
    val ext = Regex("\\.[a-z0-9]+$").find(given.lowercase())?.value ?: ""
    val name = if (plain.isEmpty() || (ext.isNotEmpty() && plain == ext.drop(1))) "file$ext" else plain
    val dot = name.lastIndexOf('.')
    val kept = if (dot > 0 && name.length - dot <= 16) name.substring(dot) else ""
    return name.dropLast(kept.length).take(maxOf(1, 64 - kept.length)) + kept
}
