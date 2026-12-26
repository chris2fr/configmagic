package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class MarkupTest {
    private fun words(text: String, mime: String = "text/x-markdown") = (blocks(text, mime).single() as Block.Words).words
    private fun looks(r: Rich) = r.marks.map { Triple(r.text.substring(it.start, it.end), it.look, it.arg) }

    @Test fun listsNestAndTasksShow() {
        assertEquals("Title\n\n•  one\n    •  two\n        1. three\n•  ☑ done\n•  ☐ todo",
            words("# Title\n\n- one\n  - two\n    1. three\n- [x] done\n- [ ] todo").text)
    }

    @Test fun wordsAreStyled() {
        val r = words("**bold** _under_ ~~gone~~ `co*de*` snake_case_name \\*not em\\*\n> quoted")
        assertEquals("bold under gone co*de* snake_case_name *not em*\n\nquoted", r.text)
        assertEquals(listOf("bold" to Look.BOLD, "under" to Look.ITALIC, "gone" to Look.STRIKE, "co*de*" to Look.CODE, "quoted" to Look.QUOTE),
            looks(r).map { it.first to it.second })
    }

    @Test fun linksOfEveryKind() {
        val r = words("[s](https://en.wikipedia.org/wiki/Fossil_(software)) [t](tel:+331) [rel](Other) [ref][r]\n\n[r]: https://ref.org \"T\"")
        assertEquals(listOf("https://en.wikipedia.org/wiki/Fossil_(software)", "tel:+331", "/Other", "https://ref.org"),
            r.marks.filter { it.look == Look.LINK }.map { it.arg })
    }

    @Test fun whatIsHostileStaysWords() {
        val r = words("<script>alert(1)</script>\n\n<b>bold?</b> [j](javascript:alert(1)) [f](file:///etc/passwd) <!-- hidden -->")
        assertTrue(r.marks.none { it.look == Look.LINK })
        assertTrue("hidden" !in r.text && "<" !in r.text)
    }

    @Test fun tablesAreSetApart() {
        val found = blocks("Before\n\n| Page | For |\n|---|---|\n| [One](/wiki?name=a) | x \\| y |\n\n| | |\n|:--|--:|\n| System | NixOS |\n\nAfter", "text/x-markdown")
        assertEquals(4, found.size)
        val first = found[1] as Block.Table
        assertEquals(listOf(listOf("Page", "For"), listOf("One", "x | y")), first.rows.map { row -> row.map { it.text } })
        assertEquals("/wiki?name=a", first.rows[1][0].marks.single().arg)
        assertEquals(listOf(emptyList<String>(), listOf("System", "NixOS")), (found[2] as Block.Table).rows.map { row -> row.map { it.text } })
    }

    @Test fun codeAndPlainStayAsTyped() {
        assertEquals("| a |\n|---|\n**x**", words("```\n| a |\n|---|\n**x**\n```").text)
        assertEquals(Rich("**x** <b>"), words("**x** <b>", "text/plain"))
    }

    @Test fun fossilWikiIsRead() {
        val r = words("<h2>Head</h2>\n\nSome [OtherPage|another page] and [https://x.org|x].\n  *  one\n  *  two\n\n<verbatim>\n**raw** [x]\n</verbatim>", "text/x-fossil-wiki")
        assertEquals("Head\n\nSome another page and x.\n\n•  one\n•  two\n\n**raw** [x]", r.text)
        assertEquals(listOf("/wiki?name=OtherPage", "https://x.org"), r.marks.filter { it.look == Look.LINK }.map { it.arg })
    }

    @Test fun picturesStandOnTheirOwn() {
        val found = blocks("Before ![a](/uv/my photo.png) <img src=\"https://x.org/p.png\" alt=\"h\"> [![in a link](b.png)](https://a.org)\n\n`![c](d e.png)`", "text/x-markdown")
        assertEquals(listOf(Block.Picture("/uv/my photo.png", "a"), Block.Picture("https://x.org/p.png", "h")), found.filterIsInstance<Block.Picture>())
        assertTrue((found.last() as Block.Words).words.text.endsWith("![c](d e.png)"))
    }

    @Test fun picturesAreFetchedWhereTheyAre() {
        val site = "https://hub.test/f/g"
        fun of(a: String, at: At = At()) = pictureSource(a, site, at)
        assertEquals(Source.Web("https://x.org/p.png"), of("https://x.org/p.png"))
        assertEquals(Source.Download("my photo.png"), of("$site/uv/my%20photo.png"))
        assertEquals(Source.InCode("trunk", "a/b.png"), of("/doc/tip/a/b.png"))
        assertEquals(Source.Attached("ab12", "shot.jpg"), of("shot.jpg", At(":ticket:ab12")))
        assertEquals(Source.InCode("trunk", "docs/i.png"), of("i.png", At("", "docs/")))
        for (no in listOf("file:///x.png", "content://x.png", "/uv/../x.png", "x.svg", "/wiki?name=a", "http://x.org/p.png")) assertEquals(no, null, of(no))
    }
}
