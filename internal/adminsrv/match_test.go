package adminsrv

import "testing"

func TestMatchNeedsAProjectCode(t *testing.T) {
	s := &Server{}
	for _, code := range []string{"", "x", "../etc", "ABCDEF0123456789ABCDEF0123456789ABCDEF01"} {
		if s.match("a@example.org", code) != nil {
			t.Errorf("%q matched", code)
		}
	}
}
