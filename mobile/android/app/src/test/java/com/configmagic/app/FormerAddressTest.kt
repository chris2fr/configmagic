package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Test

class FormerAddressTest {
    @Test
    fun formerAddressesAreReadAsToday() {
        assertEquals("https://configmagic.com/f/", ServerApi.today("https://hub.configmagic.com/f/"))
        assertEquals("configmagic.com", ServerApi.today("hub.configmagic.com"))
        assertEquals("https://configmagic.com/f/", ServerApi.today("https://fossil.configmagic.com/"))
        assertEquals("https://hub.configmagic.com.example.org/", ServerApi.today("https://hub.configmagic.com.example.org/"))
        assertEquals("", ServerApi.today(""))
    }
}
