//go:build !bundled

package fossilbin

func carried() bool { return false }

func extract(string) (string, error) { return "", nil }

func unpack(string, string) (string, error) { return "", nil }
