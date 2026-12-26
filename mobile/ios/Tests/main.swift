// Checks of App/AppLink.swift, run by the build: swiftc App/AppLink.swift Tests/main.swift
let good = [
    "configmagic://configmagic.com/f/chris": "https://configmagic.com/f/chris",
    "configmagic://hub.example.org/f/essai/": "https://hub.example.org/f/essai",
    "configmagic://configmagic.com": "https://configmagic.com",
    "configmagic://connect?server=https%3A%2F%2Fconfigmagic.com": "https://configmagic.com",
    "configmagic://clone?url=https%3A%2F%2Ffossil.example.org%2Fessai&name=essai": "https://fossil.example.org/essai",
]
let bad = [
    "configmagic://configmagic/hub", "https://configmagic.com", "configmagic://clone",
    "configmagic://clone?url=http://a.example.org/", "configmagic://connect?server=file:///etc/passwd",
    "configmagic://clone?url=https://user:pw@a.example.org/", "configmagic://a.example.org/x?y=1",
    "configmagic://delete?url=https://a.example.org/", "configmagic://connect?server=%zz",
]
for (link, want) in good {
    precondition(appLinkAddress(link)?.absoluteString == want, "\(link) should give \(want)")
}
for link in bad {
    precondition(appLinkAddress(link) == nil, "\(link) should be refused")
}
print("links ok")
