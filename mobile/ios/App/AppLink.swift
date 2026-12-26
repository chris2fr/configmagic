import Foundation

/// The https address a configmagic:// link names, or nil for a link not to be followed. The same
/// links as the other apps': `configmagic://host/path`, `configmagic://clone?url=https://…`, and
/// `configmagic://connect?server=https://…`. Anyone can write such a link, so only a plain https
/// address comes out of it, and the person is asked before it is opened.
func appLinkAddress(_ raw: String) -> URL? {
    guard raw.count <= 4000, raw.hasPrefix("configmagic:") else { return nil }
    var rest = String(raw.dropFirst("configmagic:".count))
    let slashes = rest.hasPrefix("//")
    if slashes { rest.removeFirst(2) }
    // a host has a dot, which tells it from an action
    let host = rest.prefix { $0 != "/" }
    if slashes && host.contains(".") && !host.contains("?") && !host.contains("#") {
        if rest.contains("?") || rest.contains("#") { return nil }
        while rest.hasSuffix("/") { rest.removeLast() }
        return plainHttps("https://" + rest)
    }
    guard let mark = rest.firstIndex(of: "?") else { return nil }
    let key: String
    switch rest[..<mark].trimmingCharacters(in: CharacterSet(charactersIn: "/")) {
    case "clone": key = "url"
    case "connect": key = "server"
    default: return nil
    }
    for pair in rest[rest.index(after: mark)...].split(separator: "&") where pair.hasPrefix(key + "=") {
        return pair.dropFirst(key.count + 1).removingPercentEncoding.flatMap(plainHttps)
    }
    return nil
}

/// address when it is https, names a host and carries no user name or password; else nil.
func plainHttps(_ address: String) -> URL? {
    guard address.count <= 2000, let u = URL(string: address), u.scheme == "https",
          let host = u.host, !host.isEmpty, u.user == nil, u.password == nil else { return nil }
    return u
}
