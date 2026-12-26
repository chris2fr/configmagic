package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class PrintTest {
    @Test fun wordsCannotBecomeMarkup() {
        val html = printable("a<b>", listOf(Piece.Words("<script>x</script> & \"y\"")))
        assertTrue(html.contains("<h1 dir=\"auto\">a&lt;b&gt;</h1>"))
        assertTrue(html.contains("&lt;script&gt;x&lt;/script&gt; &amp; &quot;y&quot;"))
        assertTrue(!html.contains("<script>"))
    }

    @Test fun rowsMakeOneTable() {
        val html = printable("t", listOf(Piece.Cells(listOf("a", "b")), Piece.Cells(listOf("c", "d")), Piece.Heading("h")))
        assertEquals(1, Regex("<table>").findAll(html).count())
        assertTrue(html.indexOf("</table>") < html.indexOf("<h2"))
    }

    @Test fun eachScreenHasItsAddress() {
        val base = "https://configmagic.com/f/essai/"
        assertEquals("https://configmagic.com/f/essai/tktview/ab12", pageAddress(base, Page.Ticket("ab12")))
        assertEquals("https://configmagic.com/f/essai/wiki?name=fr%2FMon%20guide", pageAddress(base, Page.WikiPage("fr/Mon guide")))
        assertEquals("https://configmagic.com/f/essai/uv/a/b%20c.pdf", pageAddress(base, Page.Download("a/b c.pdf")))
    }
}
