//go:build !unix

package auth

// lockFile does nothing here: two servers sharing one file is a matter for Unix machines.
func lockFile(string) (func(), error) { return func() {}, nil }
