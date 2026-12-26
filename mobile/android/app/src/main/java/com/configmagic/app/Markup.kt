package com.configmagic.app

import android.graphics.Typeface
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.RelativeSizeSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan
import android.text.style.URLSpan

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

/** A stretch of a page: words, or a table with its rows of cells (the first row its head, or empty). */
sealed class Block {
    data class Words(val text: String) : Block()
    data class Table(val rows: List<List<String>>) : Block()
}

/** The tables of a Markdown text, set apart from the words around them; in code they stay as typed. */
fun blocks(text: String, mimetype: String): List<Block> {
    if (mimetype != "text/x-markdown" && mimetype != "text/markdown") return listOf(Block.Words(text))
    val lines = text.replace("\r\n", "\n").split('\n')
    val rule = Regex("^\\|(\\s*:?-+:?\\s*\\|)+(\\s*:?-+:?)?\\s*$")
    fun cells(line: String) = line.trim().removePrefix("|").replace(Regex("(?<!\\\\)\\|\\s*$"), "")
        .split(Regex("(?<!\\\\)\\|")).map { it.replace("\\|", "|").trim() }
    val out = mutableListOf<Block>()
    val words = mutableListOf<String>()
    var code = false
    var i = 0
    fun flush() {
        if (words.any { it.isNotBlank() }) out.add(Block.Words(words.joinToString("\n").trim('\n')))
        words.clear()
    }
    while (i < lines.size) {
        val line = lines[i].trim()
        if (line.startsWith("```")) code = !code
        if (!code && line.startsWith("|") && i + 1 < lines.size && rule.matches(lines[i + 1].trim())) {
            flush()
            val head = cells(line)
            val rows = mutableListOf(if (head.all { it.isEmpty() }) emptyList() else head)
            i += 2
            while (i < lines.size && lines[i].trim().startsWith("|")) rows.add(cells(lines[i++]))
            out.add(Block.Table(rows))
            continue
        }
        words.add(lines[i])
        i++
    }
    flush()
    return out
}

/** An address written as it is, without the punctuation that ends the sentence around it. */
private val bareLink = Regex("(?:https?://|mailto:)[^\\s<>\"'\\[\\]|]*[^\\s<>\"'\\[\\]|.,;:!?)]")

fun bareLinks(text: CharSequence): List<IntRange> = bareLink.findAll(text).map { it.range }.toList()

/** Whether a link of a page can be followed: a web or mail address, or one inside the project. */
fun followable(address: String) = Regex("^(https?://|mailto:|/(?!/))[^\\s]*$", RegexOption.IGNORE_CASE).matches(address)

/** Links are their words, to be touched; **bold** and `code` are shown as such. */
private fun inline(line: String): CharSequence {
    val out = SpannableStringBuilder()
    var at = 0
    for (m in Regex("\\[([^\\]]*)]\\(([^)]*)\\)|\\*\\*(.+?)\\*\\*|`([^`]+)`").findAll(line)) {
        out.append(line, at, m.range.first)
        val start = out.length
        fun span(what: Any) = out.setSpan(what, start, out.length, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        val words = m.groups[1]?.value
        val address = m.groups[2]?.value
        val bold = m.groups[3]?.value
        if (words != null && address != null) {
            out.append(words.ifEmpty { address })
            // an address that cannot be followed stays to be read
            if (followable(address)) span(URLSpan(address)) else if (words.isNotEmpty() && words != address && !address.startsWith("#")) out.append(" (").append(address).append(")")
        } else if (bold != null) {
            out.append(inline(bold))
            span(StyleSpan(Typeface.BOLD))
        } else {
            out.append(m.groupValues[4])
            span(TypefaceSpan("monospace"))
        }
        at = m.range.last + 1
    }
    out.append(line.substring(at))
    return out
}

/** A timeline comment in words: Fossil writes links as [hash|shown] and some tags into them. */
fun plainComment(comment: String): String =
    stripTags(comment.replace(Regex("\\[[0-9a-f]{6,}\\|([^\\]]*)]"), "$1").replace(Regex("\\[([0-9a-f]{10})[0-9a-f]*]"), "$1"))
