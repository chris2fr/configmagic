package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LinkTest {
    private fun found(s: String) = bareLinks(s).map { s.substring(it) }

    @Test fun typedAddressesAreFound() {
        assertEquals(listOf("https://a.org/x_y?z=1", "mailto:a@b.org"), found("see (https://a.org/x_y?z=1), or mailto:a@b.org."))
        assertEquals(listOf("http://a.org"), found("[http://a.org|words]"))
    }

    @Test fun anyKindIsFollowedButScriptsAndFiles() {
        for (ok in listOf("https://a.org", "/wiki?name=A", "tel:+331", "configmagic://x", "geo:0,0")) assertTrue(ok, followable(ok))
        for (no in listOf("//evil.example", "javascript:alert(1)", "data:text/html,x", "file:///x", "content://x", "intent://x", "words")) assertFalse(no, followable(no))
    }
}
