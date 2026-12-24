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
        // the hub's own address alone asks the desktop app to sign in: it names no project
        if (rest.trimEnd('/') == "hub.configmagic.com") return null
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

/**
 * Where a listed project is served. The administration server lists a project kept in a folder as
 * "fossil/essai", while fossil.example.org serves it as /essai: a first folder named like the hub's
 * own host is not part of the address.
 */
fun projectBase(cloneUrl: String?, hub: String, name: String): String {
    var address = plainHttps(cloneUrl.orEmpty())
        ?: (hub.trimEnd('/') + "/" + name.split("/").joinToString("/") { java.net.URLEncoder.encode(it, "UTF-8").replace("+", "%20") })
    val u = java.net.URL(address)
    // ConfigMagic Hub serves the folder "fossil" as part of /f itself
    val hubbed = u.host == "hub.configmagic.com"
    val folder = if (hubbed) "fossil" else u.host.substringBefore('.')
    val under = if (hubbed) "/f/" else "/"
    if (name.startsWith("$folder/") && u.path.startsWith("$under$folder/")) {
        address = address.replaceFirst(u.authority + under + folder + "/", u.authority + under)
    }
    return address
}
