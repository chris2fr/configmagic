//go:build !linux && !darwin && !windows

package sso

func platformKeys() SecretStore { return nil }
