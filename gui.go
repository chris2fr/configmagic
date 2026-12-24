package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/guiserver"
)

func runGUI(args []string) {
	fs := flag.NewFlagSet("gui", flag.ExitOnError)
	noOpen := fs.Bool("no-open", false, "do not open a browser")
	port := fs.Int("port", 0, "port to listen on (default: random)")
	embed := fs.Bool("embed", false, "for an editor that shows the interface in a frame (with --no-open)")
	autoStop := fs.Bool("auto-stop", false, "stop once the page is closed")
	_ = fs.Parse(args)
	if l, found, err := core.LinkFromArgs(fs.Args()); found {
		if err != nil {
			die(err)
		}
		core.SetStartLink(l)
	}

	guiserver.Version = version
	r, err := guiserver.StartWith(guiserver.Options{Port: *port, Embed: *embed, AutoStop: *autoStop})
	if err != nil {
		die(err)
	}
	// Stop any Fossil web interface we started when this program is stopped.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; core.StopFossilUIs(); os.Exit(0) }()
	fmt.Println("ConfigMagic GUI:", r.URL)
	if !*noOpen {
		openBrowser(r.URL)
	}
	if err := r.Wait(); err != nil {
		die(err)
	}
	core.StopFossilUIs()
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
}
