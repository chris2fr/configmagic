package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class AppLinkTest {
    @Test fun accepted() {
        assertEquals("https://fossil.example.org/essai", appLinkAddress("configmagic://fossil.example.org/essai/"))
        assertEquals("https://a.example.org/r", appLinkAddress("configmagic://clone?url=https%3A%2F%2Fa.example.org%2Fr&name=r"))
        assertEquals("https://a.example.org/r", appLinkAddress("configmagic:clone?url=https://a.example.org/r"))
    }

    @Test fun refused() {
        for (bad in listOf("", "https://a.example.org/", "configmagic://open?url=https://a.example.org/",
            "configmagic://user:pw@a.example.org/r", "configmagic://a.example.org/r?x=1", "configmagic://nodot/r",
            "configmagic://clone?url=http://a.example.org/", "configmagic://clone?url=javascript:alert(1)",
            "configmagic://clone?url=%zz")) assertNull(bad, appLinkAddress(bad))
    }
}
