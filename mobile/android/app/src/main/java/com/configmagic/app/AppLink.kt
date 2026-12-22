package com.configmagic.app

import java.net.URI
import java.net.URLDecoder

/**
 * The project address a configmagic:// link names, or null. The two forms of the desktop app
 * (internal/core/applink.go): configmagic://host/project and configmagic://clone?url=https://…
 * Only a plain https address is accepted.
 */
fun appLinkAddress(raw: String): String? {
    if (raw.length > 4000 || !raw.startsWith("configmagic:")) return null
    var rest = raw.removePrefix("configmagic:")
    val slashes = rest.startsWith("//")
    rest = rest.removePrefix("//")
    val host = rest.substringBefore('/')
    if (slashes && '.' in host && '?' !in host && '#' !in host) {
        if ('?' in rest || '#' in rest) return null
        return plainHttps("https://" + rest.trimEnd('/'))
    }
    if (rest.substringBefore('?').trim('/') != "clone") return null
    val url = rest.substringAfter('?', "").split('&').firstOrNull { it.startsWith("url=") } ?: return null
    return try {
        plainHttps(URLDecoder.decode(url.removePrefix("url="), "UTF-8"))
    } catch (e: IllegalArgumentException) {
        null
    }
}

/** address when it is https, names a host and carries no user name or password; else null. */
fun plainHttps(address: String): String? = try {
    val u = URI(address)
    if (address.length <= 2000 && u.scheme == "https" && !u.host.isNullOrEmpty() && u.userInfo == null) address else null
} catch (e: java.net.URISyntaxException) {
    null
}
