package core

// What "connect to a server" starts with, when nothing is stored yet: the public ConfigMagic
// server, the login service its people use and the public client the apps sign in with. They
// are only suggestions: the person can change every one of them, and a server already signed
// in to keeps its own. A build can replace them (or empty them, for no suggestion at all):
//
//	go build -ldflags "-X github.com/chris2fr/configmagic/internal/core.DefaultServer=https://fossil.example.org/ \
//	  -X github.com/chris2fr/configmagic/internal/core.DefaultIssuer=https://sso.example.org/realms/team \
//	  -X github.com/chris2fr/configmagic/internal/core.DefaultClientID=configmagic-cli"
//
// (the desktop app is built the same way: wails build -ldflags "…"). They are public
// addresses and a public client name, never secrets.
var (
	DefaultServer   = "https://fossil.configmagic.com/"
	DefaultIssuer   = "https://key.resdigita.org/realms/master"
	DefaultClientID = "configmagic-cli"
)

// ServerDefaults is the same, as the settings window receives it.
type ServerDefaults struct {
	Server   string `json:"server"`
	Issuer   string `json:"issuer"`
	ClientID string `json:"client_id"`
}

// Defaults returns what this build suggests for "connect to a server".
func Defaults() ServerDefaults {
	return ServerDefaults{Server: DefaultServer, Issuer: DefaultIssuer, ClientID: DefaultClientID}
}
