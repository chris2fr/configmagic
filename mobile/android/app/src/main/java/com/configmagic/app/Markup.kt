package com.configmagic.app

import android.graphics.Typeface
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.QuoteSpan
import android.text.style.RelativeSizeSpan
import android.text.style.StrikethroughSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan
import android.text.style.URLSpan
import org.commonmark.ext.gfm.strikethrough.Strikethrough
import org.commonmark.ext.gfm.strikethrough.StrikethroughExtension
import org.commonmark.ext.gfm.tables.TableBlock
import org.commonmark.ext.gfm.tables.TableCell
import org.commonmark.ext.gfm.tables.TableRow
import org.commonmark.ext.gfm.tables.TablesExtension
import org.commonmark.ext.task.list.items.TaskListItemMarker
import org.commonmark.ext.task.list.items.TaskListItemsExtension
import org.commonmark.node.*
import org.commonmark.parser.Parser

/*
 * Wiki pages, posts, tickets and the chat. Markdown is read by commonmark-java (CommonMark, with
 * tables, strikethrough and task lists); Fossil's own wiki format is first put in its words. HTML
 * written in a page is not run: only its words are shown. Nothing is fetched by reading.
 */

enum class Look { BOLD, ITALIC, STRIKE, CODE, HEADING, QUOTE, LINK }

/** A look over a stretch of words; [arg] is a link's address or a heading's level. */
data class Mark(val start: Int, val end: Int, val look: Look, val arg: String = "")

data class Rich(val text: String, val marks: List<Mark> = emptyList())

/** A stretch of a page: words, or a table with its rows of cells (the first row its head, or empty). */
sealed class Block {
    data class Words(val words: Rich) : Block()
    data class Table(val rows: List<List<Rich>>) : Block()
    data class Picture(val address: String, val words: String) : Block()
}

private val parser: Parser by lazy {
    Parser.builder().extensions(listOf(TablesExtension.create(), StrikethroughExtension.create(), TaskListItemsExtension.create())).build()
}

fun blocks(text: String, mimetype: String): List<Block> {
    val source = text.replace("\r\n", "\n").replace('\r', '\n')
    if (mimetype == "text/plain") return listOf(Block.Words(Rich(source)))
    val wiki = mimetype != "text/x-markdown" && mimetype != "text/markdown"
    return Reader(!wiki).run {
        children(parser.parse(if (wiki) fromFossilWiki(source) else spacedPictures(source)))
        done()
    }
}

/** A picture whose file name has spaces is put between < >, as Markdown wants; code is left alone. */
internal fun spacedPictures(text: String): String {
    val code = Regex("^ {0,3}(?:```|~~~)[\\s\\S]*?(?:^ {0,3}(?:```|~~~)|(?![\\s\\S]))|`[^`\n]*`", RegexOption.MULTILINE)
    val spaced = Regex("!\\[([^\\]\n]*)]\\(([^()<>\n\"']*[^()<>\n\"' ] [^()<>\n\"']*[^()<>\n\"' ])\\)")
    fun quoted(part: String) = spaced.replace(part) { "![" + it.groupValues[1] + "](<" + it.groupValues[2] + ">)" }
    val out = StringBuilder()
    var at = 0
    for (found in code.findAll(text)) {
        out.append(quoted(text.substring(at, found.range.first))).append(found.value)
        at = found.range.last + 1
    }
    return out.append(quoted(text.substring(at))).toString()
}

/** A page as one piece of styled text; a table's cells are set side by side. */
fun markup(text: String, mimetype: String): CharSequence {
    val out = SpannableStringBuilder()
    for (block in blocks(text, mimetype)) {
        if (out.isNotEmpty()) out.append("\n\n")
        when (block) {
            is Block.Words -> out.append(styled(block.words))
            is Block.Table -> block.rows.filter { it.isNotEmpty() }.forEachIndexed { r, row ->
                if (r > 0) out.append("\n")
                row.forEachIndexed { c, cell -> if (c > 0) out.append("  |  "); out.append(styled(cell)) }
            }
            is Block.Picture -> out.append("🖼 ").append(block.words.ifEmpty { block.address })
        }
    }
    return out
}

fun styled(rich: Rich): CharSequence {
    val out = SpannableStringBuilder(rich.text)
    for (m in rich.marks) {
        fun span(what: Any) = out.setSpan(what, m.start, m.end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        when (m.look) {
            Look.BOLD -> span(StyleSpan(Typeface.BOLD))
            Look.ITALIC -> span(StyleSpan(Typeface.ITALIC))
            Look.STRIKE -> span(StrikethroughSpan())
            Look.CODE -> span(TypefaceSpan("monospace"))
            Look.QUOTE -> span(QuoteSpan())
            Look.LINK -> span(URLSpan(m.arg))
            Look.HEADING -> {
                span(StyleSpan(Typeface.BOLD))
                span(RelativeSizeSpan(when (m.arg) { "1" -> 1.4f; "2" -> 1.25f; else -> 1.1f }))
            }
        }
    }
    return out
}

/** [pictures]: whether a picture may stand on its own; in a table cell it stays a link. */
private class Reader(private val breaks: Boolean, private val pictures: Boolean = true) {
    private var linked = 0
    private val out = mutableListOf<Block>()
    private val words = StringBuilder()
    private val marks = mutableListOf<Mark>()
    private var indent = ""

    fun done(): List<Block> {
        flush()
        return out
    }

    private fun flush() {
        val kept = words.toString().trimEnd()
        if (kept.isNotBlank()) out.add(Block.Words(Rich(kept, marks.filter { it.start < kept.length }.map { it.copy(end = minOf(it.end, kept.length)) })))
        words.clear()
        marks.clear()
    }

    private fun marked(look: Look, arg: String = "", inner: () -> Unit) {
        val at = words.length
        inner()
        // a table inside has emptied the words: nothing is left to mark
        if (words.length > at) marks.add(Mark(at, words.length, look, arg))
    }

    fun children(node: Node) {
        var child = node.firstChild
        while (child != null) {
            read(child)
            child = child.next
        }
    }

    /** A new line for what comes next, with a blank one before it outside lists. */
    private fun line(blank: Boolean) {
        if (words.isEmpty()) return
        while (words.last() == '\n') words.deleteCharAt(words.length - 1)
        words.append(if (blank) "\n\n" else "\n")
    }

    private fun read(node: Node) {
        when (node) {
            is Heading -> { line(true); marked(Look.HEADING, node.level.toString()) { children(node) } }
            is Paragraph -> {
                if (node.parent !is ListItem) line(true) else if (node.previous != null && node.previous !is TaskListItemMarker) { line(false); words.append(indent) }
                children(node)
            }
            is BlockQuote -> { line(true); marked(Look.QUOTE) { children(node) } }
            is BulletList, is OrderedList -> {
                line(node.parent !is ListItem)
                var n = (node as? OrderedList)?.markerStartNumber ?: 1
                var item = node.firstChild
                while (item != null) {
                    if (item.previous != null) line(false)
                    val before = indent
                    words.append(indent).append(if (node is OrderedList) "${n++}. " else "•  ")
                    indent = "$before    "
                    children(item)
                    indent = before
                    item = item.next
                }
            }
            is TaskListItemMarker -> words.append(if (node.isChecked) "☑ " else "☐ ")
            is FencedCodeBlock -> { line(true); marked(Look.CODE) { words.append(node.literal.trimEnd('\n')) } }
            is IndentedCodeBlock -> { line(true); marked(Look.CODE) { words.append(node.literal.trimEnd('\n')) } }
            is ThematicBreak -> { line(true); words.append("———") }
            is TableBlock -> { flush(); table(node) }
            is HtmlBlock -> {
                line(true)
                html(node.literal.trim())
            }
            is HtmlInline -> if (Regex("^<br\\b", RegexOption.IGNORE_CASE).containsMatchIn(node.literal)) words.append("\n") else html(node.literal)
            is Text -> words.append(node.literal)
            is SoftLineBreak -> words.append(if (breaks) "\n" else " ")
            is HardLineBreak -> words.append("\n")
            is Code -> marked(Look.CODE) { words.append(node.literal) }
            is StrongEmphasis -> marked(Look.BOLD) { children(node) }
            is Emphasis -> marked(Look.ITALIC) { children(node) }
            is Strikethrough -> marked(Look.STRIKE) { children(node) }
            is Link -> { linked++; link(node.destination) { children(node) }; linked-- }
            // a picture is a link to it
            is Image -> {
                val alt = Reader(breaks, false).let { r -> r.children(node); (r.done().firstOrNull() as? Block.Words)?.words?.text.orEmpty() }
                picture(node.destination, alt)
            }
            is LinkReferenceDefinition -> {}
            else -> children(node)
        }
    }

    /** Of the HTML written in a page, its words and its pictures. */
    private fun html(source: String) {
        val img = Regex("<img\\b[^>]*>", RegexOption.IGNORE_CASE)
        val text = source.replace(Regex("<!--[\\s\\S]*?-->"), "")
        var at = 0
        for (found in img.findAll(text)) {
            words.append(untag(text.substring(at, found.range.first)))
            fun of(name: String) = Regex("\\s$name\\s*=\\s*(?:\"([^\"]*)\"|'([^']*)'|([^\\s>]+))", RegexOption.IGNORE_CASE).find(found.value)
                ?.let { m -> stripTags(m.groupValues.drop(1).firstOrNull { it.isNotEmpty() }.orEmpty()) }.orEmpty()
            picture(of("src"), of("alt"))
            at = found.range.last + 1
        }
        words.append(untag(text.substring(at)))
    }

    /** A picture stands on its own; one that is a link, or in a table, stays words. */
    private fun picture(address: String, alt: String) {
        if (pictures && linked == 0 && address.isNotEmpty()) {
            flush()
            out.add(Block.Picture(address, alt))
        } else link(address) { words.append("🖼 ").append(alt.ifEmpty { address }) }
    }

    private fun link(destination: String, inner: () -> Unit) {
        val address = when {
            destination.startsWith("#") -> ""
            // one with no scheme and no / is a name in the project
            !destination.contains(Regex("^([a-zA-Z][a-zA-Z0-9+.-]*:|/)")) -> if (destination.isEmpty()) "" else "/" + destination.removePrefix("./")
            else -> destination
        }
        val at = words.length
        if (followable(address) && marks.none { it.look == Look.LINK && it.end > at }) marked(Look.LINK, address, inner) else {
            inner()
            // an address that cannot be followed stays to be read
            if (destination.isNotEmpty() && !destination.startsWith("#") && words.substring(at) != destination) words.append(" (").append(destination).append(")")
        }
    }

    private fun table(node: TableBlock) {
        val rows = mutableListOf<List<Rich>>()
        var part = node.firstChild
        while (part != null) {
            var row = part.firstChild
            while (row is TableRow) {
                val cells = mutableListOf<Rich>()
                var cell = row.firstChild
                while (cell is TableCell) {
                    val inner = Reader(breaks, false)
                    inner.children(cell)
                    cells.add((inner.done().firstOrNull() as? Block.Words)?.words ?: Rich(""))
                    cell = cell.next
                }
                rows.add(cells)
                row = row.next
            }
            part = part.next
        }
        if (rows.isNotEmpty() && rows[0].all { it.text.isEmpty() }) rows[0] = emptyList() // a table without a head
        out.add(Block.Table(rows))
    }
}

private fun stripTags(line: String) = line.replace(Regex("</?[A-Za-z][^>]*>"), "")
    .replace("&lt;", "<").replace("&gt;", ">").replace("&quot;", "\"").replace("&nbsp;", " ").replace("&amp;", "&")

private fun untag(html: String) = stripTags(
    html.replace(Regex("<!--[\\s\\S]*?-->"), "").replace(Regex("<br\\s*/?>", RegexOption.IGNORE_CASE), "\n"),
)

/** Fossil's own wiki format in Markdown's words: its lists, its [address|words] and the common tags. */
internal fun fromFossilWiki(text: String): String {
    val i = setOf(RegexOption.IGNORE_CASE)
    val verbatim = Regex("<(verbatim|pre)\\b[^>]*>([\\s\\S]*?)</\\1>", i)
    fun words(part: String): String {
        var s = Regex("<h([1-6])\\b[^>]*>([\\s\\S]*?)</h\\1>", i).replace(part) { "\n\n" + "#".repeat(it.groupValues[1].toInt()) + " " + it.groupValues[2].trim() + "\n\n" }
        s = Regex("<a\\b[^>]*?href\\s*=\\s*[\"']?([^\"'\\s>]+)[^>]*>([\\s\\S]*?)</a>", i).replace(s) { "[${it.groupValues[2]}](${it.groupValues[1]})" }
        s = s.replace(Regex("<li\\b[^>]*>", i), "\n- ").replace(Regex("</?(p|ul|ol|div)\\b[^>]*>", i), "\n\n")
            .replace(Regex("</?(b|strong)>", i), "**").replace(Regex("</?(i|em)>", i), "*").replace(Regex("</?(code|tt)>", i), "`")
        val m = setOf(RegexOption.MULTILINE)
        s = Regex("^ {2,}\\*(?: {2,}|\t)", m).replace(s, "- ")
        s = Regex("^ {2,}#(?: {2,}|\t)", m).replace(s, "1. ")
        s = Regex("^[ \t]+(?!- |1\\. )", m).replace(s, "")
        return Regex("\\[([^\\]|\n]+?)\\s*(?:\\|\\s*([^\\]\n]*))?](?!\\()").replace(s) {
            val to = it.groupValues[1]
            val label = it.groupValues[2].ifEmpty { to }
            when {
                Regex("^(https?://|mailto:|/)", RegexOption.IGNORE_CASE).containsMatchIn(to) -> "[$label](<$to>)"
                Regex("^[0-9a-fA-F]{4,}$").matches(to) || to.startsWith("#") || Regex("^[ xX]$").matches(to) -> it.groupValues[2].ifEmpty { it.value }
                else -> "[$label](/wiki?name=" + java.net.URLEncoder.encode(to, "UTF-8").replace("+", "%20") + ")"
            }
        }
    }
    val out = StringBuilder()
    var at = 0
    for (found in verbatim.findAll(text)) {
        out.append(words(text.substring(at, found.range.first)))
        out.append("\n```\n").append(found.groupValues[2].trim('\n')).append("\n```\n")
        at = found.range.last + 1
    }
    return out.append(words(text.substring(at))).toString()
}

/** An address written as it is, without the punctuation that ends the sentence around it. */
private val bareLink = Regex("(?:[a-z][a-z0-9+.-]*://|mailto:|tel:|sms:|geo:|magnet:|\\bwww\\.)[^\\s<>\"'\\[\\]|]*[^\\s<>\"'\\[\\]|.,;:!?)]", RegexOption.IGNORE_CASE)

private val scripted = Regex("^\\s*(javascript|vbscript|data|file|content|intent|android-app):", RegexOption.IGNORE_CASE)

fun bareLinks(text: CharSequence): List<IntRange> = bareLink.findAll(text).map { it.range }.filter { !scripted.containsMatchIn(text.substring(it)) }.toList()

/**
 * Whether a link of a page can be followed: an address of any kind the phone may have a program
 * for, or one inside the project; not a script, nor a file or a private part of the phone.
 */
fun followable(address: String) =
    Regex("^([a-z][a-z0-9+.-]*:|/(?!/))\\S*$", RegexOption.IGNORE_CASE).matches(address) && !scripted.containsMatchIn(address)

/** A timeline comment in words: Fossil writes links as [hash|shown] and some tags into them. */
fun plainComment(comment: String): String =
    stripTags(comment.replace(Regex("\\[[0-9a-f]{6,}\\|([^\\]]*)]"), "$1").replace(Regex("\\[([0-9a-f]{10})[0-9a-f]*]"), "$1"))
