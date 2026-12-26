package core

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// releaseFilesURL is where the files of a release are (a variable for the tests).
var releaseFilesURL = "https://github.com/chris2fr/configmagic/releases/download/"

const maxUpdate = 300 << 20

// Updated says what an update did and what is left to do.
type Updated struct {
	Version   string `json:"version"`
	Restart   bool   `json:"restart,omitempty"`   // the new program is in place: it runs from the next start
	Installer string `json:"installer,omitempty"` // to be run while the program quits
	Manual    string `json:"manual,omitempty"`    // it cannot be done from here: a command, or a page
}

const (
	downloadPage = "https://www.configmagic.com/en/download/"
	allUsers     = "wget -qO- https://www.configmagic.com/install.sh | sh -s -- --all-users"
)

// LatestRelease asks now, at the person's request, for a release newer than current; "" for none.
func LatestRelease(current string) (string, error) {
	if !releaseRe.MatchString(current) {
		return "", errors.New("this build is not a release: it does not update itself")
	}
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Get(latestReleaseURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var r struct {
		Tag string `json:"tag_name"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&r) != nil || !releaseRe.MatchString(r.Tag) {
		return "", fmt.Errorf("GitHub did not name the latest release (it answered %d)", resp.StatusCode)
	}
	if newerRelease(r.Tag, current) {
		return r.Tag, nil
	}
	return "", nil
}

// SelfUpdate brings this program to the latest release. desktop says it is the desktop app,
// not the command line program. Every file is checked against the release's SHA256SUMS.txt.
func SelfUpdate(current string, desktop bool) (Updated, error) {
	exe, err := os.Executable()
	if err != nil {
		return Updated{}, err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return selfUpdate(current, desktop, exe, runtime.GOOS, runtime.GOARCH)
}

func selfUpdate(current string, desktop bool, exe, system, arch string) (Updated, error) {
	tag, err := LatestRelease(current)
	if err != nil {
		return Updated{}, err
	}
	if tag == "" {
		return Updated{}, errors.New("there is no newer version")
	}
	out, dir := Updated{Version: tag}, filepath.Dir(exe)
	switch {
	case desktop && system == "windows":
		// only an installed app: the portable one is where the person put it
		if _, err := os.Stat(filepath.Join(dir, "uninstall.exe")); err != nil {
			out.Manual = downloadPage
			return out, nil
		}
		into := filepath.Join(HomeDir(), "update")
		if err := os.MkdirAll(into, 0o700); err != nil {
			return out, err
		}
		file, err := fetchRelease(tag, "ConfigMagic-windows-"+arch+"-setup.exe", into)
		if err != nil {
			return out, err
		}
		out.Installer = filepath.Join(into, "ConfigMagic-setup.exe")
		return out, os.Rename(file, out.Installer)
	case desktop && system == "linux" && arch == "amd64":
		if !writableDir(dir) {
			out.Manual = allUsers
			return out, nil
		}
		file, err := fetchRelease(tag, "ConfigMagic-linux-amd64.tar.gz", dir)
		if err != nil {
			return out, err
		}
		defer os.Remove(file)
		// the app, and the command line program beside it if it is there
		wanted := map[string]string{"ConfigMagic": exe}
		if cli := filepath.Join(dir, "configmagic"); cli != exe {
			if _, err := os.Stat(cli); err == nil {
				wanted["configmagic"] = cli
			}
		}
		out.Restart = true
		return out, unpack(file, wanted)
	case !desktop && strings.HasPrefix(filepath.Base(exe), "configmagic"):
		if !writableDir(dir) {
			out.Manual = downloadPage
			if system == "linux" {
				out.Manual = allUsers
			}
			return out, nil
		}
		name := "configmagic-" + system + "-" + arch
		if system == "windows" {
			name += ".exe"
		}
		file, err := fetchRelease(tag, name, dir)
		if err != nil {
			return out, err
		}
		out.Restart = true
		return out, replaceProgram(file, exe)
	}
	out.Manual = downloadPage
	return out, nil
}

// writableDir says whether files can be made there: not in /usr or a package's own store.
func writableDir(dir string) bool {
	f, err := os.CreateTemp(dir, ".configmagic-*")
	if err != nil {
		return false
	}
	f.Close()
	return os.Remove(f.Name()) == nil
}

// replaceProgram puts file in the place of a program that may be running.
func replaceProgram(file, at string) error {
	if err := os.Chmod(file, 0o755); err != nil {
		os.Remove(file)
		return err
	}
	// Windows lets a running program be renamed, not written over
	old := at + ".old"
	_ = os.Remove(old)
	if runtime.GOOS == "windows" {
		if err := os.Rename(at, old); err != nil {
			os.Remove(file)
			return err
		}
	}
	if err := os.Rename(file, at); err != nil {
		if runtime.GOOS == "windows" {
			_ = os.Rename(old, at)
		}
		os.Remove(file)
		return err
	}
	return nil
}

// fetchRelease downloads one file of a release into dir, under a temporary name, and keeps it
// only when it is what the release's list of checksums says.
func fetchRelease(tag, name, dir string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Minute}
	get := func(file string) (io.ReadCloser, error) {
		resp, err := client.Get(releaseFilesURL + tag + "/" + file)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("GitHub did not send %s (it answered %d)", file, resp.StatusCode)
		}
		return resp.Body, nil
	}
	list, err := get("SHA256SUMS.txt")
	if err != nil {
		return "", err
	}
	defer list.Close()
	want := ""
	for lines := bufio.NewScanner(io.LimitReader(list, 1<<20)); lines.Scan(); {
		if f := strings.Fields(lines.Text()); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		return "", fmt.Errorf("the release %s has no %s", tag, name)
	}
	body, err := get(name)
	if err != nil {
		return "", err
	}
	defer body.Close()
	out, err := os.CreateTemp(dir, ".update-*")
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, hash), io.LimitReader(body, maxUpdate+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && (n > maxUpdate || hex.EncodeToString(hash.Sum(nil)) != want) {
		err = fmt.Errorf("the download of %s does not match its checksum", name)
	}
	if err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

// unpack takes the wanted programs out of the archive and puts each in its place; nothing
// else in it is written, and nothing is replaced unless all could be read.
func unpack(archive string, wanted map[string]string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	ready := map[string]string{} // the new file: where it goes
	defer func() {
		for file := range ready {
			os.Remove(file)
		}
	}()
	for t := tar.NewReader(gz); ; {
		h, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		at, ok := wanted[path.Clean(h.Name)]
		if !ok || h.Typeflag != tar.TypeReg {
			continue
		}
		out, err := os.CreateTemp(filepath.Dir(at), ".update-*")
		if err != nil {
			return err
		}
		ready[out.Name()] = at
		_, err = io.Copy(out, io.LimitReader(t, maxUpdate))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	if len(ready) != len(wanted) {
		return errors.New("the archive does not hold the program")
	}
	for file, at := range ready {
		if err := replaceProgram(file, at); err != nil {
			return err
		}
	}
	return nil
}

// RunAfterQuit starts a program once this one has had the time to close: the installer, or
// the new version of the app (which would otherwise hand itself to the one still open).
func RunAfterQuit(program string) error {
	if runtime.GOOS == "windows" {
		return exec.Command(program).Start()
	}
	return exec.Command("/bin/sh", "-c", `sleep 1; exec "$0"`, program).Start()
}
