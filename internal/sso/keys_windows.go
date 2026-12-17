//go:build windows

package sso

import (
	"errors"
	"fmt"
	"strconv"
	"syscall"
	"unsafe"
)

// winCreds uses the Windows Credential Manager through advapi32. One credential
// holds at most 2560 bytes and a login (access, id and refresh tokens) can be
// larger, so the secret is split over numbered credentials.
type winCreds struct{}

var (
	advapi    = syscall.NewLazyDLL("advapi32.dll")
	credWrite = advapi.NewProc("CredWriteW")
	credRead  = advapi.NewProc("CredReadW")
	credDel   = advapi.NewProc("CredDeleteW")
	credFree  = advapi.NewProc("CredFree")
)

const (
	credTypeGeneric      = 1
	credPersistLocalMach = 2
	chunkSize            = 2000
	errorNotFound        = 1168 // ERROR_NOT_FOUND
	maxChunks            = 64
)

type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func platformKeys() SecretStore {
	if err := advapi.Load(); err != nil {
		return nil
	}
	return winCreds{}
}

func target(account string, i int) string {
	return keychainService + "/" + account + "/" + strconv.Itoa(i)
}

func (winCreds) writeOne(account string, i int, data []byte) error {
	name, err := syscall.UTF16PtrFromString(target(account, i))
	if err != nil {
		return err
	}
	user, _ := syscall.UTF16PtrFromString("configmagic")
	c := credential{Type: credTypeGeneric, TargetName: name, CredentialBlobSize: uint32(len(data)), Persist: credPersistLocalMach, UserName: user}
	if len(data) > 0 {
		c.CredentialBlob = &data[0]
	}
	r, _, e := credWrite.Call(uintptr(unsafe.Pointer(&c)), 0)
	if r == 0 {
		return fmt.Errorf("CredWrite: %v", e)
	}
	return nil
}

func (winCreds) readOne(account string, i int) ([]byte, error) {
	name, err := syscall.UTF16PtrFromString(target(account, i))
	if err != nil {
		return nil, err
	}
	var p *credential
	r, _, e := credRead.Call(uintptr(unsafe.Pointer(name)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&p)))
	if r == 0 {
		if errno, ok := e.(syscall.Errno); ok && errno == errorNotFound {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("CredRead: %v", e)
	}
	defer credFree.Call(uintptr(unsafe.Pointer(p)))
	b := make([]byte, p.CredentialBlobSize)
	if p.CredentialBlobSize > 0 {
		copy(b, unsafe.Slice(p.CredentialBlob, p.CredentialBlobSize))
	}
	return b, nil
}

func (w winCreds) Get(account string) (string, error) {
	var all []byte
	for i := 0; i < maxChunks; i++ {
		b, err := w.readOne(account, i)
		if err != nil {
			if errors.Is(err, ErrNotFound) && i > 0 {
				break
			}
			return "", err
		}
		all = append(all, b...)
		if len(b) < chunkSize {
			break
		}
	}
	return string(all), nil
}

func (w winCreds) Set(account, secret string) error {
	_ = w.Delete(account)
	data := []byte(secret)
	for i := 0; ; i++ {
		n := len(data)
		if n > chunkSize {
			n = chunkSize
		}
		if err := w.writeOne(account, i, data[:n]); err != nil {
			_ = w.Delete(account)
			return err
		}
		data = data[n:]
		if n < chunkSize { // a short chunk ends the secret, so Get knows when to stop
			return nil
		}
		if len(data) == 0 { // exact multiple: an empty chunk ends it
			return w.writeOne(account, i+1, nil)
		}
	}
}

func (w winCreds) Delete(account string) error {
	for i := 0; i < maxChunks+1; i++ {
		name, err := syscall.UTF16PtrFromString(target(account, i))
		if err != nil {
			return err
		}
		r, _, e := credDel.Call(uintptr(unsafe.Pointer(name)), credTypeGeneric, 0)
		if r == 0 {
			if errno, ok := e.(syscall.Errno); ok && errno == errorNotFound {
				return nil
			}
			return fmt.Errorf("CredDelete: %v", e)
		}
	}
	return nil
}
