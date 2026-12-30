package com.configmagic.app

import java.text.SimpleDateFormat
import java.util.Locale
import java.util.TimeZone

/** Times come from Fossil and the Hub in UTC; they are shown in the zone chosen in the account. */
object Times {
    const val DEFAULT = "Europe/Paris"
    var zone = DEFAULT

    private val shape = Regex("""(\d{4}-\d\d-\d\d)[ T](\d\d:\d\d)(:\d\d)?(\.\d+)?Z?""")

    /** "2026-12-30 13:05" in that zone, for a time the server gave in UTC; anything else as it is. */
    fun show(s: String): String {
        val m = shape.matchEntire(s) ?: return s
        val read = SimpleDateFormat("yyyy-MM-dd HH:mm", Locale.ROOT).apply { timeZone = TimeZone.getTimeZone("UTC") }
        val write = SimpleDateFormat("yyyy-MM-dd HH:mm", Locale.ROOT).apply { timeZone = TimeZone.getTimeZone(zone) }
        return write.format(read.parse("${m.groupValues[1]} ${m.groupValues[2]}") ?: return s)
    }

    /** The zones to choose from: the places, and UTC. */
    fun zones(): List<String> = listOf("UTC") + TimeZone.getAvailableIDs().filter { '/' in it && !it.startsWith("Etc/") && !it.startsWith("SystemV/") }.sorted()
}
