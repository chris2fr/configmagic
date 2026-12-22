//go:build !linux && !darwin && !freebsd

package console

func freeSpace(string) (int64, bool) { return 0, false }
