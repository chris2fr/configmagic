package com.configmagic.app

import org.junit.Assert.assertEquals
import org.junit.Test

class ProjectIconTest {
    // the same hues as ownColor in web/index.html gives these names
    @Test fun aNameHasTheHueOfTheWebPages() {
        assertEquals(97, ProjectIcon.hue("a"))
        assertEquals((97 * 31 + 98) % 360, ProjectIcon.hue("ab"))
    }
}
