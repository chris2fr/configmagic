package com.configmagic.app

import java.net.URLEncoder

/** One line of a screen as it goes to paper: a heading, some words, or the cells of a table's row. */
sealed class Piece {
    data class Heading(val text: String) : Piece()
    data class Words(val text: String) : Piece()
    data class Cells(val cells: List<String>) : Piece()
}

private fun escaped(s: String) = s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace("\"", "&quot;")

/** The page the printer gets: what is on the screen, without its buttons and boxes. */
fun printable(title: String, pieces: List<Piece>): String {
    val out = StringBuilder("<!doctype html><meta charset=\"utf-8\"><title>").append(escaped(title)).append("</title><style>")
        .append("body{font:11pt sans-serif}h1{font-size:15pt}h2{font-size:12pt;margin:1em 0 .3em}p{white-space:pre-wrap;overflow-wrap:anywhere;margin:.35em 0}")
        .append("table{width:100%;border-collapse:collapse;margin:.5em 0}td{border:1px solid #bbb;padding:3px 5px;vertical-align:top;overflow-wrap:anywhere}")
        .append("</style><h1 dir=\"auto\">").append(escaped(title)).append("</h1>")
    var table = false
    for (piece in pieces) {
        if (piece is Piece.Cells != table) {
            table = !table
            out.append(if (table) "<table>" else "</table>")
        }
        when (piece) {
            is Piece.Heading -> out.append("<h2 dir=\"auto\">").append(escaped(piece.text)).append("</h2>")
            is Piece.Words -> out.append("<p dir=\"auto\">").append(escaped(piece.text)).append("</p>")
            is Piece.Cells -> out.append("<tr>").also { piece.cells.forEach { c -> out.append("<td dir=\"auto\">").append(escaped(c)).append("</td>") } }.append("</tr>")
        }
    }
    if (table) out.append("</table>")
    return out.toString()
}

private fun q(s: String) = URLEncoder.encode(s, "UTF-8").replace("+", "%20")

/** The address of the same thing in the project's own web pages, to be sent to somebody. */
fun pageAddress(base: String, page: Page): String = base.trimEnd('/') + when (page) {
    Page.Home -> "/"
    Page.History -> "/timeline"
    is Page.Search -> "/search?y=a&s=" + q(page.words)
    is Page.Checkin -> "/info/" + q(page.id)
    is Page.Files -> "/dir?ci=" + q(page.ref) + (if (page.folder.isEmpty()) "" else "&name=" + q(page.folder))
    is Page.FileText -> "/file?name=" + q(page.name) + "&ci=" + q(page.ref)
    Page.Branches -> "/brlist"
    Page.Tags -> "/taglist"
    Page.Tickets, Page.NewTicket -> "/reportlist"
    is Page.Ticket -> "/tktview/" + q(page.id)
    Page.Wiki, Page.NewPage -> "/wcontent"
    is Page.WikiPage -> "/wiki?name=" + q(page.name)
    is Page.EditPage -> "/wiki?name=" + q(page.name)
    Page.Forum, Page.NewThread -> "/forum"
    is Page.Thread -> "/forumpost/" + q(page.id)
    is Page.EditPost -> "/forumpost/" + q(page.thread)
    Page.Chat -> "/chat"
    Page.Downloads -> "/uvlist"
    is Page.Download -> "/uv/" + q(page.name).replace("%2F", "/")
}
