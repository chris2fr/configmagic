package server

import "os"

// ownFossilHome gives Fossil an empty home folder for a command run by hand: a service's
// account often has none that can be written (/var/empty), and Fossil keeps its settings there.
// The function it gives back restores what was, and removes the folder.
func ownFossilHome() (func(), error) {
	dir, err := os.MkdirTemp("", "configmagic-home-")
	if err != nil {
		return nil, err
	}
	was := map[string]string{}
	for _, name := range []string{"HOME", "FOSSIL_HOME"} {
		if v, ok := os.LookupEnv(name); ok {
			was[name] = v
		}
		_ = os.Setenv(name, dir)
	}
	return func() {
		for _, name := range []string{"HOME", "FOSSIL_HOME"} {
			if v, ok := was[name]; ok {
				_ = os.Setenv(name, v)
			} else {
				_ = os.Unsetenv(name)
			}
		}
		_ = os.RemoveAll(dir)
	}, nil
}
