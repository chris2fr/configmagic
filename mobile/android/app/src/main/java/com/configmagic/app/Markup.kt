package com.configmagic.app

import android.graphics.Typeface
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.RelativeSizeSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan

/**
 * Wiki pages and posts as styled text: the common Markdown (headings, lists, code, bold) and,
 * for Fossil's own wiki format and HTML, the words without the tags. Nothing is executed and
 * nothing is fetched.
 */
fun markup(text: String, mimetype: String): CharSequence {
    if (mimetype == "text/plain") return text
    val out = SpannableStringBuilder()
    val plainWiki = mimetype != "text/x-markdown" && mimetype != "text/markdown"
    var code = false
    fun add(s: CharSequence, vararg spans: Any) {
        val at = out.length
        out.append(s)
        spans.forEach { out.setSpan(it, at, out.length, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE) }
    }
    for (raw in text.replace("\r\n", "\n").split('\n')) {
        if (raw.trimStart().startsWith("```")) {
            code = !code
            continue
        }
        if (code || raw.trimStart().startsWith("|")) {
            add(raw, TypefaceSpan("monospace"))
            add("\n")
            continue
        }
        val bare = raw.replace(Regex("<((?:https?://|mailto:)[^\\s<>]+)>"), "$1") // an address in <> is not a tag
        var line = if (plainWiki || bare.contains('<')) stripTags(bare) else bare
        val heading = Regex("^(#{1,6})\\s+(.*?)\\s*#*$").find(line)
        if (heading != null) {
            val size = when (heading.groupValues[1].length) { 1 -> 1.4f; 2 -> 1.25f; else -> 1.1f }
            add(inline(heading.groupValues[2]), StyleSpan(Typeface.BOLD), RelativeSizeSpan(size))
            add("\n")
            continue
        }
        line = line.replace(Regex("^(\\s*)[-*+]\\s+"), "$1•  ")
        add(inline(line))
        add("\n")
    }
    return out.trimEnd()
}

private fun stripTags(line: String) = line.replace(Regex("</?[A-Za-z][^>]*>"), "")
    .replace("&lt;", "<").replace("&gt;", ">").replace("&quot;", "\"").replace("&nbsp;", " ").replace("&amp;", "&")

/** Links keep their words and address; **bold** and `code` are shown as such. */
private fun inline(line: String): CharSequence {
    val linked = line.replace(Regex("\\[([^\\]]*)]\\(([^)]*)\\)")) { m ->
        val (words, address) = m.destructured
        if (words.isEmpty() || words == address) address else "$words ($address)"
    }
    val out = SpannableStringBuilder()
    var at = 0
    for (m in Regex("\\*\\*(.+?)\\*\\*|`([^`]+)`").findAll(linked)) {
        out.append(linked, at, m.range.first)
        val start = out.length
        val bold = m.groups[1]
        out.append(bold?.value ?: m.groupValues[2])
        out.setSpan(if (bold != null) StyleSpan(Typeface.BOLD) else TypefaceSpan("monospace"), start, out.length, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        at = m.range.last + 1
    }
    out.append(linked.substring(at))
    return out
}

/** A timeline comment in words: Fossil writes links as [hash|shown] and some tags into them. */
fun plainComment(comment: String): String =
    stripTags(comment.replace(Regex("\\[[0-9a-f]{6,}\\|([^\\]]*)]"), "$1").replace(Regex("\\[([0-9a-f]{10})[0-9a-f]*]"), "$1"))
