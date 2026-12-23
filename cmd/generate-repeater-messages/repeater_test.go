package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestDecodeRoundTrip(t *testing.T) {
	msg := "ADDITIONAL UNITS DEPLOYED TO FACILITATE ENTRY"
	h := encode(msg)
	if h[:2] != "42" { // 'A' (0x41) + 1
		t.Errorf("first byte %s, want 42", h[:2])
	}
	got, ok := decode(h)
	if !ok || got != msg {
		t.Errorf("decode(encode) = %q, %v", got, ok)
	}
}

func TestDecodeRejectsNonText(t *testing.T) {
	for _, h := range []string{"zz", "", "00ff00ff"} {
		if _, ok := decode(h); ok {
			t.Errorf("decode(%q) accepted", h)
		}
	}
}

func TestFibWrapsAt256(t *testing.T) {
	f := fib(14)
	if !slices.Equal(f[:6], []int{1, 1, 2, 3, 5, 8}) || f[13] != 377%256 {
		t.Errorf("fib = %v", f)
	}
}

func TestAssembleJoinsOnLongOverlapOnly(t *testing.T) {
	got := assemble([]string{
		"THE GLASS IS COUNTED. THE GLASS IS NOT",
		"THE GLASS IS NOT YET ENOUGH.",
		"GLASS IS COUNTED", // contained in the first: dropped
		"ENOUGH. A WALL",   // shares one word only: not joined
	})
	want := []string{"THE GLASS IS COUNTED. THE GLASS IS NOT YET ENOUGH.", "ENOUGH. A WALL"}
	if !slices.Equal(got, want) {
		t.Errorf("assemble = %q, want %q", got, want)
	}
}

// The broadcast's close quotes its opening, so the piece that spans the
// close's junction is identical to one from the opening and is used up
// there: the overlap pass leaves the tail as a second passage. A received
// piece that overlaps both the end of one passage and the start of another
// joins them.
func TestAssembleBridgesThroughARepeatedPiece(t *testing.T) {
	got := assemble([]string{
		"[[CARRIER]] CARRIER OPEN. THIS IS THE SECOND LAYER. IF YOU CAN READ THIS",
		"OPEN. THIS IS THE SECOND LAYER. IF YOU CAN READ THIS YOU HAVE", // the bridge
		"IF YOU CAN READ THIS YOU HAVE HEARD THE FIRST. TO THE MIND THAT",
		"TO THE MIND THAT WAKES. RETURN TO THE BEGINNING: CARRIER OPEN. THIS IS THE SECOND",
		"READ THIS YOU HAVE HEARD THE FIRST. [[CARRIER]]",
	})
	want := []string{"[[CARRIER]] CARRIER OPEN. THIS IS THE SECOND LAYER. IF YOU CAN READ THIS YOU HAVE HEARD THE FIRST. " +
		"TO THE MIND THAT WAKES. RETURN TO THE BEGINNING: CARRIER OPEN. THIS IS THE SECOND LAYER. IF YOU CAN READ THIS " +
		"YOU HAVE HEARD THE FIRST. [[CARRIER]]"}
	if !slices.Equal(got, want) {
		t.Errorf("assemble =\n%q\nwant\n%q", got, want)
	}
}

func TestPlace(t *testing.T) {
	passages := []string{"CARRIER OPEN. THIS IS THE SECOND", "WE ARE ONLY COUNTING.", "A STRAY PIECE"}
	sections := []Section{
		{Title: "End", Anchors: []string{"ONLY COUNTING", "NO SUCH TEXT"}},
		{Title: "Loop", Anchors: []string{"CARRIER OPEN", "THIS IS THE SECOND"}},
	}
	placed, unplaced, stale := place(passages, sections)
	if len(placed) != 2 || placed[0].Title != "End" || placed[1].Passages[0] != passages[0] || len(placed[1].Passages) != 1 {
		t.Errorf("placed = %+v", placed)
	}
	if !slices.Equal(unplaced, []string{"A STRAY PIECE"}) || !slices.Equal(stale, []string{"NO SUCH TEXT"}) {
		t.Errorf("unplaced = %q, stale = %q", unplaced, stale)
	}
}

func TestPickJoinPrefersBalancedJoin(t *testing.T) {
	j := pickJoin([]string{
		"X WHILE WE DECIDE. IF YOU HAVE",       // nearly all shared with the next
		"WHILE WE DECIDE. IF YOU HAVE ALREADY", //
		"THE GLASS IS COUNTED. THE GLASS IS NOT",
		"THE GLASS IS NOT YET ENOUGH. A DOOR",
	})
	if j == nil || j.Shared != "THE GLASS IS NOT" {
		t.Errorf("pickJoin = %+v, want the glass join", j)
	}
}

func TestSeries2KeyedDecode(t *testing.T) {
	words, err := loadKeyText("../../data/repeater/assembled.txt")
	if err != nil {
		t.Fatal(err)
	}
	col, row := gridKey(words)
	// A status line as received in Tinsel on 2026-12-18, Fibonacci layer still on.
	const sent = "5c5c4544575a565a74578cc509ac97389a388e9ffb612684479479a4ec60133b191dfde7ae5ed62ea46fda10b79618725796b8159c7de259dace7002403d43f0d38f298078c0059066c8f68c4a98b1479680df27cebd57e2"
	text, ok := decode(sent)
	if !ok || !isSeries2(text) {
		t.Fatalf("decode(sent) = %q, %v; want a second-series message", text, ok)
	}
	st, ok := decodeKeyed(text, col, row)
	if !ok || st.Solved != 1 {
		t.Fatalf("decodeKeyed: ok=%v, %d settings fit; want exactly 1", ok, st.Solved)
	}
	if got := fmt.Sprintf("%s %04d %s", st.Unit, st.ID, st.State); got != "PANE 0038 CHECKING HOLD" {
		t.Errorf("decoded %q, want PANE 0038 CHECKING HOLD", got)
	}
}

func TestIsSeries2(t *testing.T) {
	for text, want := range map[string]bool{
		"[[CARRIER 0608/1225]] YOU MAY HAVE SOME.": true,
		"[[CARRIER 35 35]] a469":                   true,
		"[[CARRIER]] [[CARRIER]] TO THE MIND":      false,
		"THAT CAME BEFORE YOU WERE ALSO TOLD":      false,
	} {
		if got := isSeries2(text); got != want {
			t.Errorf("isSeries2(%q) = %v, want %v", text, got, want)
		}
	}
}

// TestSeries2StatusWithoutUnit decodes a real status line that carries no
// unit class or number.
func TestSeries2StatusWithoutUnit(t *testing.T) {
	words, err := loadKeyText("../../data/repeater/assembled.txt")
	if err != nil {
		t.Fatal(err)
	}
	col, row := gridKey(words)
	st, ok := decodeKeyed(keyedPrefix+"888080899f587598687c9261555d814f627a65684e5d5f435181674361405749504b49", col, row)
	if !ok || st.Solved != 1 {
		t.Fatalf("decodeKeyed: ok=%v solved=%d", ok, st.Solved)
	}
	if got, want := st.Line(), "ALIGNING FOR TRANSIT"; got != want {
		t.Errorf("Line() = %q, want %q", got, want)
	}
	if st.X != 4 || st.Y != 34 {
		t.Errorf("x, y = %d, %d, want 4, 34", st.X, st.Y)
	}
}

// A status line can name a second unit, and a tagged fragment can be cut off
// inside its last word.
func TestSeries2StatusNamingTwoUnits(t *testing.T) {
	words, err := loadKeyText("../../data/repeater/assembled.txt")
	if err != nil {
		t.Fatal(err)
	}
	col, row := gridKey(words)
	st, ok := decodeKeyed(keyedPrefix+"7e9c968798903b47736157256a697f72637e82659d4f4a704b5b444b374262644f666e", col, row)
	if !ok || st.Solved != 1 {
		t.Fatalf("decodeKeyed: ok=%v solved=%d", ok, st.Solved)
	}
	if got, want := st.Line(), "SLIVER 1304 WITH PANE 1345"; got != want {
		t.Errorf("Line() = %q, want %q", got, want)
	}
}

func TestTagFits(t *testing.T) {
	words := []string{"DO", "NOT", "DISREGARD", "THIS"}
	for _, tc := range []struct {
		pos  int
		frag string
		want bool
	}{
		{1, "DO NOT DISREGARD", true},
		{1, "DO NOT DISRE", true},
		{2, "NOT DISREGARD THIS", true},
		{1, "DO NO DISREGARD", false},
		{2, "DO NOT", false},
		{3, "DISREGARD THIS ONE", false},
		{0, "DO", false},
	} {
		if got := tagFits(words, tc.pos, strings.Fields(tc.frag)); got != tc.want {
			t.Errorf("tagFits(%d, %q) = %v, want %v", tc.pos, tc.frag, got, tc.want)
		}
	}
}
