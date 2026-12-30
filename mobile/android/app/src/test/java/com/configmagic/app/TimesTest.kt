package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Test

class TimesTest {
    @Test fun parisInWinterAndInSummer() {
        Times.zone = Times.DEFAULT
        assertEquals("2026-12-30 14:05", Times.show("2026-12-30 13:05:09"))
        assertEquals("2026-07-01 01:30", Times.show("2026-06-30T23:30:00Z"))
        assertEquals("2026-12-30", Times.show("2026-12-30"))
        assertEquals("", Times.show(""))
    }
}
