package icalendar

import (
	"strings"
	"testing"
)

func TestTokenizeGroupParamsOnlyOnHead(t *testing.T) {
	const n = 20000
	lines := make([]string, 0, n+2)
	lines = append(lines, "BEGIN:VCALENDAR")
	for i := 0; i < n; i++ {
		lines = append(lines, "a.b:c")
	}
	lines = append(lines, "END:VCALENDAR")

	tok, err := tokenize(strings.Join(lines, "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	props := tok.components["VCALENDAR"][0].properties["b"]
	if len(props) != n {
		t.Fatalf("got %d properties, want %d", len(props), n)
	}
	if got := len(props[0].Params); got != n-1 {
		t.Errorf("head has %d params, want %d", got, n-1)
	}
	for i, p := range props[1:] {
		if len(p.Params) != 0 {
			t.Fatalf("member %d has %d params, want 0", i+1, len(p.Params))
		}
	}
}
