package icalendar

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func calendarOf(body []string) string {
	return "BEGIN:VCALENDAR\r\n" + strings.Join(body, "\r\n") + "\r\nEND:VCALENDAR"
}

func repeated(line string, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = line
	}
	return lines
}

func allocatedBy(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func TestTokenizeGroupParamsOnlyOnHead(t *testing.T) {
	const n = 20000
	tok, err := tokenize(calendarOf(repeated("a.b:c", n)))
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

func TestTokenizeUnmatchedBeginsUseLinearMemory(t *testing.T) {
	input := calendarOf(repeated("BEGIN:X", 10000))
	var err error
	alloc := allocatedBy(func() { _, err = tokenize(input) })
	if err != nil {
		t.Fatal(err)
	}
	// A forward scan for END per BEGIN line allocated about 500 MB here.
	if alloc > 50<<20 {
		t.Errorf("allocated %d MB", alloc>>20)
	}
}

func TestTokenizeLongFoldedLineUsesLinearMemory(t *testing.T) {
	input := calendarOf(append([]string{"X:a"}, repeated(" a", 30000)...))
	var tok *token
	var err error
	alloc := allocatedBy(func() { tok, err = tokenize(input) })
	if err != nil {
		t.Fatal(err)
	}
	if got := len(tok.components["VCALENDAR"][0].properties["X"][0].Value); got != 30001 {
		t.Errorf("unfolded value has %d characters, want 30001", got)
	}
	if alloc > 50<<20 {
		t.Errorf("allocated %d MB", alloc>>20)
	}
}

func nested(depth int) string {
	var lines []string
	for i := 0; i < depth; i++ {
		lines = append(lines, fmt.Sprintf("BEGIN:L%d", i))
	}
	lines = append(lines, "X:a")
	for i := depth - 1; i >= 0; i-- {
		lines = append(lines, fmt.Sprintf("END:L%d", i))
	}
	return strings.Join(lines, "\r\n")
}

func TestTokenizeNestingDepth(t *testing.T) {
	if _, err := tokenize(nested(maxComponentDepth)); err != nil {
		t.Errorf("depth %d: %v", maxComponentDepth, err)
	}
	if _, err := tokenize(nested(maxComponentDepth + 1)); err == nil {
		t.Errorf("depth %d: no error", maxComponentDepth+1)
	}
}

func TestTokenizeNestedComponents(t *testing.T) {
	tok, err := tokenize(calendarOf([]string{
		"BEGIN:VEVENT", "UID:1", "BEGIN:VALARM", "ACTION:DISPLAY", "END:VALARM", "END:VEVENT",
		"BEGIN:VEVENT", "UID:2", "END:VEVENT",
	}))
	if err != nil {
		t.Fatal(err)
	}
	events := tok.components["VCALENDAR"][0].components["VEVENT"]
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	if uid := events[1].properties["UID"][0].Value; uid != "2" {
		t.Errorf("second event UID is %q, want 2", uid)
	}
	if len(events[0].components["VALARM"]) != 1 {
		t.Errorf("first event has no alarm")
	}
}
