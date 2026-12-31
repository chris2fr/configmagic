package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Test

class NamesTest {
    @Test
    fun plainNames() {
        assertEquals("my_report_final.pdf", plainName("My  Report (final).PDF"))
        assertEquals("ete_a_la_plage.jpg", plainName("Été   à__la plage .jpg"))
        assertEquals("file.env", plainName(".env"))
        assertEquals("file.docx", plainName("отчёт.docx"))
        assertEquals("file", plainName("   "))
        val long = plainName("A".repeat(90) + ".pdf")
        assertEquals(64, long.length)
        assertEquals("a.pdf", long.takeLast(5))
    }
}
