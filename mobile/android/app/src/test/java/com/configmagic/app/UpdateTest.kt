package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class UpdateTest {
    @Test
    fun onlyAReleaseTagIsAsked() {
        assertTrue(Update.isTag("v0.3.0"))
        assertFalse(Update.isTag("v0.3.0/../../x"))
        assertFalse(Update.isTag(""))
    }

    @Test
    fun theChecksumOfTheAppIsFound() {
        val sum = "a".repeat(64)
        assertEquals(sum, Update.sumOf("${"b".repeat(64)}  other\n$sum  ${Update.APK}\n", Update.APK))
        assertEquals("", Update.sumOf("short  ${Update.APK}", Update.APK))
    }
}
