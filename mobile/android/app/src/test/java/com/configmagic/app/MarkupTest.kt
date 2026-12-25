package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Test

class MarkupTest {
    @Test
    fun tablesAreSetApart() {
        val text = "Before\n\n| Page | For |\n|---|---|\n| [One](/wiki?name=a) | x \\| y |\n\n| | |\n|:--|--:|\n| System | NixOS |\nAfter"
        assertEquals(
            listOf(
                Block.Words("Before"),
                Block.Table(listOf(listOf("Page", "For"), listOf("[One](/wiki?name=a)", "x | y"))),
                Block.Table(listOf(emptyList(), listOf("System", "NixOS"))),
                Block.Words("After"),
            ),
            blocks(text, "text/x-markdown"),
        )
    }

    @Test
    fun codeAndOtherFormatsStayAsTyped() {
        val code = "```\n| a |\n|---|\n```"
        assertEquals(listOf(Block.Words(code)), blocks(code, "text/x-markdown"))
        assertEquals(listOf(Block.Words("| a |\n|---|")), blocks("| a |\n|---|", "text/x-fossil-wiki"))
    }
}
