package cue

import (
	"strings"
	"testing"
)

// TestCueLabelsAreUnique checks that a cue number can only appear once in a
// stack. The label is how everybody refers to a cue: the operator calls it, and
// ONCUE and ONEND hang other cues off it, so a stack with the same number twice
// has no single answer to what cue 20 is.
func TestCueLabelsAreUnique(t *testing.T) {
	head := "HOIST LX1 LINE 4 LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0\n" +
		"HOIST LX2 LINE 8 LOW 0.5 HIGH 14.0 SPEED 1.20 ACCEL 0.60 CAPACITY 500 PARK 12.0\n"

	_, err := Parse("x", head+`CUE 20
MOVE LX1 TO 6.0 IN 10.0
CUE 20
MOVE LX2 TO 6.0 IN 10.0
`)
	if err == nil {
		t.Fatal("a stack with cue 20 in it twice should not parse")
	}
	for _, want := range []string{"line 5", "cue 20", "already in the stack", "line 3"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal %q says nothing about %q", err, want)
		}
	}

	// The same holds however far apart the two entries are, and whatever
	// triggers they carry.
	_, err = Parse("x", head+`CUE 10
MOVE LX1 TO 6.0 IN 10.0
CUE 20 ONEND 10 AFTER 1.0
MOVE LX2 TO 6.0 IN 10.0
CUE 30
MOVE LX1 TO 12.0 IN 10.0
CUE 20 AFTER 2.0
MOVE LX2 TO 12.0 IN 10.0
`)
	if err == nil {
		t.Fatal("cue 20 is already in the stack")
	}
	if !strings.Contains(err.Error(), "line 9") {
		t.Fatalf("the refusal %q does not point at the second entry", err)
	}

	// Labels that only look alike are still different cues.
	show, err := Parse("x", head+`CUE 20
MOVE LX1 TO 6.0 IN 10.0
CUE 20.5
MOVE LX2 TO 6.0 IN 10.0
CUE 200
MOVE LX1 TO 12.0 IN 10.0
CUE 20A
MOVE LX2 TO 12.0 IN 10.0
`)
	if err != nil {
		t.Fatalf("four different labels should parse: %v", err)
	}
	if len(show.Cues) != 4 {
		t.Fatalf("%d cues in the stack", len(show.Cues))
	}
	seen := make(map[string]bool)
	for _, entry := range show.Cues {
		if seen[entry.Label] {
			t.Fatalf("cue %s appears twice in %+v", entry.Label, show.Cues)
		}
		seen[entry.Label] = true
		if got, ok := show.Cue(entry.Label); !ok || got.SrcLine != entry.SrcLine {
			t.Fatalf("looking up cue %s gave line %d, want %d", entry.Label, got.SrcLine, entry.SrcLine)
		}
	}
}
