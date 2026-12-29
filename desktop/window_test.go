package main

import (
	"regexp"
	"testing"
)

func TestProjectWindowArgument(t *testing.T) {
	w := ProjectWindow{Key: "équipe/atelier", Path: "équipe/atelier", View: "wiki"}
	got := windowArg([]string{"-x", w.arg()})
	if got == nil || *got != w {
		t.Fatalf("read back %+v", got)
	}
	if !regexp.MustCompile(`^com\.configmagic\.desktop\.p[0-9a-f]+$`).MatchString(w.lockID()) {
		t.Fatal(w.lockID())
	}
	if w.lockID() == (ProjectWindow{Key: "garage"}).lockID() {
		t.Fatal("two projects share a window")
	}
	for _, bad := range []string{windowFlag + "%%", windowFlag + "e30", "configmagic://x.example/p"} {
		if windowArg([]string{bad}) != nil {
			t.Fatal("accepted", bad)
		}
	}
}
