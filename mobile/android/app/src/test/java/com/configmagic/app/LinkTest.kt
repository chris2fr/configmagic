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

    @Test fun onlyWebMailAndOwnAddressesAreFollowed() {
        assertTrue(followable("https://a.org"))
        assertTrue(followable("/wiki?name=A"))
        assertFalse(followable("//evil.example"))
        assertFalse(followable("javascript:alert(1)"))
        assertFalse(followable("intent://x"))
    }
}
