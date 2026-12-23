package main

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"fmt"
	htmltpl "html/template"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rsned/spacemolt-kb/internal/kbnav"
)

// exampleBytes is how many bytes the worked decode example walks through.
const exampleBytes = 12

// stepView is one row of the worked decode example.
type stepView struct {
	Hex  string
	Key  int
	Sum  string // "0x42 − 1"
	Char string
}

// joinView shows one real overlap join: the tail of A that matches the
// head of B, and the joined text.
type joinView struct {
	APre, Shared, BPost string
	K                   int
}

// fragView is one row of the fragment table.
type fragView struct {
	N         int
	FirstSeen string
	Copies    int
	Source    string
	Text      string
	Hex       string
}

// countView is one line of a tally.
type countView struct {
	Name string
	N    int
}

// systemView names a system and links to its page when the KB has one.
type systemView struct {
	Name, Href string
}

// statusView is one row of the status-line table.
type statusView struct {
	FirstSeen string
	System    systemView
	Line      string
	X, Y      int
	Copies    int
	Hex       string
}

// taggedView is one position-tagged fragment of the first message.
type taggedView struct {
	Pos, Row, Col int
	Text          string
	FirstSeen     string
	System        systemView
}

// dayView is one day of status lines: how many were first heard and the
// highest unit number among them.
type dayView struct {
	Day   string
	Lines int
	Max   string
}

// keyStepView is one column of the worked second-series decode.
type keyStepView struct {
	Hex      string
	Col, Row int
	Char     string
}

// gridRowView is one row of the word grid with its character total.
type gridRowView struct {
	N     int
	Words []string
	Total int
}

// series2View is everything the second-series part of the page shows.
type series2View struct {
	NStatus, NCopies, NUnits, NSystems, NTagged, NUnsolved int
	NTagMatch, NTagWords                                   int
	First, Last                                            string
	Units, States                                          []countView
	Days                                                   []dayView
	Rows                                                   []statusView
	Tagged                                                 []taggedView
	Example                                                *statusView
	Steps                                                  []keyStepView
	Grid                                                   []gridRowView
	ColTotals                                              []int
	Side, Cells                                            int
}

type pageView struct {
	SiteHeader  htmltpl.HTML
	S2          series2View
	NFrags      int
	NCopies     int
	NPassages   int
	NPlaced     int
	MinOverlap  int
	ExampleText string
	ExampleHex  string
	Steps       []stepView
	Fib         string
	Join        *joinView
	Sections    []PlacedSection
	Unplaced    []string
	Frags       []fragView
}

// pickJoin finds a pair of fragments that overlap, to show the join on real
// text. It prefers the pair where both sides add the most text of their own
// (the larger of the two shortest unshared ends), so the example shows a real
// join rather than one fragment nearly inside the other.
func pickJoin(texts []string) *joinView {
	slices.Sort(texts)
	var best *joinView
	bestScore := 0
	for _, a := range texts {
		for _, b := range texts {
			if a == b || strings.Contains(a, b) || strings.Contains(b, a) {
				continue
			}
			k := overlap(a, b)
			if k == 0 {
				continue
			}
			if score := min(len(a)-k, len(b)-k); score > bestScore {
				bestScore = score
				best = &joinView{APre: a[:len(a)-k], Shared: b[:k], BPost: b[k:], K: k}
			}
		}
	}
	return best
}

// seenAt shortens a stored timestamp to "2026-12-15 16:05Z".
func seenAt(ts string) string {
	if len(ts) < 16 {
		return "—"
	}
	return strings.Replace(ts[:16], "T", " ", 1) + "Z"
}

// systemOf turns a system id into a readable name, linked when the system
// has a page under systemsDir.
func systemOf(id, systemsDir string) systemView {
	if id == "" {
		return systemView{Name: "—"}
	}
	parts := strings.Split(id, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	v := systemView{Name: strings.Join(parts, " ")}
	if _, err := os.Stat(filepath.Join(systemsDir, id, "index.html")); err == nil {
		v.Href = "../systems/" + id + "/"
	}
	return v
}

// tally counts names and returns them most frequent first.
func tally(names []string) []countView {
	n := map[string]int{}
	for _, s := range names {
		n[s]++
	}
	var out []countView
	for s, c := range n {
		out = append(out, countView{Name: s, N: c})
	}
	slices.SortFunc(out, func(a, b countView) int {
		return cmp.Or(cmp.Compare(b.N, a.N), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// buildSeries2 decodes the second-series store against the word grid.
func buildSeries2(second []Fragment, words []string, systemsDir string) series2View {
	col, row := gridKey(words)
	v := series2View{Side: gridSize, Cells: gridSize * gridSize, ColTotals: col[:]}
	for r := range gridSize {
		v.Grid = append(v.Grid, gridRowView{N: r + 1, Words: words[r*gridSize : (r+1)*gridSize], Total: row[r]})
	}
	units, systems, covered := map[string]bool{}, map[string]bool{}, map[int]bool{}
	dayLines, dayMax := map[string]int{}, map[string]int{}
	var unitNames, states []string
	for _, f := range second {
		t, ok := decode(f.Hex)
		if !ok {
			continue
		}
		if m := taggedRE.FindStringSubmatch(t); m != nil {
			var pos int
			_, _ = fmt.Sscanf(m[1], "%d", &pos)
			v.Tagged = append(v.Tagged, taggedView{
				Pos: pos, Row: (pos-1)/gridSize + 1, Col: (pos-1)%gridSize + 1,
				Text: m[2], FirstSeen: seenAt(f.FirstSeen), System: systemOf(f.System, systemsDir),
			})
			// The tag is honest when the fragment's words sit at that place
			// in our own ordering of the first message.
			fw := strings.Fields(m[2])
			if tagFits(words, pos, fw) {
				v.NTagMatch++
				for i := range fw {
					covered[pos+i] = true
				}
			}
			continue
		}
		st, ok := decodeKeyed(t, col, row)
		if !ok || st.Solved != 1 {
			v.NUnsolved++
			continue
		}
		if f.FirstSeen != "" {
			if v.First == "" || f.FirstSeen < v.First {
				v.First = f.FirstSeen
			}
			v.Last = max(v.Last, f.FirstSeen)
		}
		v.NCopies += f.Copies
		if st.Unit != "" {
			if key := fmt.Sprintf("%s%04d", st.Unit, st.ID); !units[key] {
				units[key] = true
				unitNames = append(unitNames, st.Unit)
			}
			if len(f.FirstSeen) >= 10 {
				day := f.FirstSeen[:10]
				dayLines[day]++
				dayMax[day] = max(dayMax[day], st.ID)
			}
		}
		if f.System != "" {
			systems[f.System] = true
		}
		// A state that names a second unit is tallied by its first word, so
		// that every such line counts as one kind of status.
		state := st.State
		if strings.ContainsAny(state, "0123456789") {
			state, _, _ = strings.Cut(state, " ")
			state += " (a second unit)"
		}
		states = append(states, state)
		sv := statusView{
			FirstSeen: seenAt(f.FirstSeen), System: systemOf(f.System, systemsDir),
			Line: st.Line(), X: st.X, Y: st.Y, Copies: f.Copies, Hex: hex.EncodeToString(st.Inner),
		}
		v.Rows = append(v.Rows, sv)
		if v.Example == nil && st.Unit != "" {
			v.Example = &sv
			plain := st.Line()
			for i := range min(exampleBytes, len(plain)) {
				c := string(plain[i])
				if c == " " {
					c = "␣"
				}
				v.Steps = append(v.Steps, keyStepView{
					Hex: fmt.Sprintf("%02x", st.Inner[i]), Col: col[(st.X+i)%gridSize], Row: row[(st.Y+i)%gridSize], Char: c,
				})
			}
		}
	}
	v.NTagWords = len(covered)
	for day, n := range dayLines {
		v.Days = append(v.Days, dayView{Day: day, Lines: n, Max: fmt.Sprintf("%04d", dayMax[day])})
	}
	slices.SortFunc(v.Days, func(a, b dayView) int { return cmp.Compare(a.Day, b.Day) })
	slices.SortFunc(v.Tagged, func(a, b taggedView) int { return cmp.Compare(a.Pos, b.Pos) })
	v.NStatus, v.NUnits, v.NSystems, v.NTagged = len(v.Rows), len(units), len(systems), len(v.Tagged)
	v.Units, v.States = tally(unitNames), tally(states)
	if len(v.First) >= 10 {
		v.First, v.Last = v.First[:10], v.Last[:10]
	}
	return v
}

func render(frags []Fragment, passages []string, placed []PlacedSection, unplaced []string, second []Fragment, words []string) (string, error) {
	v := pageView{
		SiteHeader: htmltpl.HTML(kbnav.Header("../")),
		S2:         buildSeries2(second, words, "kb/systems"),
		NFrags:     len(frags),
		NPassages:  len(passages),
		NPlaced:    len(passages) - len(unplaced),
		MinOverlap: minOverlap,
		Sections:   placed,
		Unplaced:   unplaced,
	}
	var texts []string
	for i, f := range frags {
		t, ok := decode(f.Hex)
		if !ok {
			continue
		}
		texts = append(texts, t)
		v.NCopies += f.Copies
		v.Frags = append(v.Frags, fragView{N: i + 1, FirstSeen: seenAt(f.FirstSeen), Copies: f.Copies, Source: f.Source, Text: t, Hex: f.Hex})
	}

	// Worked example: the start of the fragment that states the key.
	v.ExampleText = "ONE. ONE. TWO. THREE. FIVE. EIGHT."
	for _, t := range texts {
		if strings.HasPrefix(t, "ONE. ") {
			v.ExampleText = t
			break
		}
	}
	v.ExampleHex = encode(v.ExampleText)
	key := fib(exampleBytes)
	for i := range min(exampleBytes, len(v.ExampleText)) {
		b := v.ExampleHex[2*i : 2*i+2]
		c := string(v.ExampleText[i])
		if c == " " {
			c = "␣"
		}
		v.Steps = append(v.Steps, stepView{Hex: b, Key: key[i], Sum: fmt.Sprintf("0x%s − %d", b, key[i]), Char: c})
	}
	var fs []string
	for _, n := range fib(16) {
		fs = append(fs, fmt.Sprint(n))
	}
	v.Fib = strings.Join(fs, ", ")
	v.Join = pickJoin(slices.Clone(texts))

	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, v); err != nil {
		return "", err
	}
	return buf.String(), nil
}

var pageTmpl = htmltpl.Must(htmltpl.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>The Repeater Broadcasts - Did You Know? - Spacemolt KB</title>
    <link rel="stylesheet" href="../smui.css">
    <style>
        .rp-lede { max-width: 72ch; }
        .rp-card {
            background: hsl(var(--card)); color: hsl(var(--card-foreground));
            border: 1px solid hsl(var(--border)); border-left: 4px solid #6c5ce7;
            border-radius: 8px; padding: 18px 20px; margin: 18px 0;
        }
        .rp-card h3 { margin: 0 0 8px 0; }
        .rp-card p { max-width: 72ch; }
        .rp-card ol { padding-left: 1.6em; max-width: 72ch; }
        .rp-stats { display: flex; flex-wrap: wrap; gap: 12px; margin: 16px 0; }
        .rp-stat { background: hsl(var(--accent)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 8px 14px; }
        .rp-stat b { display: block; font-size: var(--text-stat, 1.4em); font-weight: 500; }
        .rp-mono, .rp-hex { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
        .rp-hex { font-size: 0.78em; color: hsl(var(--muted-foreground)); overflow-wrap: anywhere; word-break: break-all; }
        .rp-steps { border-collapse: collapse; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 0.9em; }
        .rp-steps td, .rp-steps th { border: 1px solid hsl(var(--border)); padding: 4px 8px; text-align: center; }
        .rp-steps th { color: hsl(var(--muted-foreground)); font-weight: 500; text-align: left; }
        .rp-scroll { overflow-x: auto; }
        pre.rp-code { background: hsl(var(--secondary)); border-radius: 6px; padding: 12px; overflow-x: auto; font-size: 0.85em; }
        .rp-join { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 0.85em; line-height: 1.7; overflow-wrap: anywhere; }
        .rp-join mark { background: #6c5ce755; color: inherit; border-radius: 3px; padding: 0 1px; }
        .rp-join .lbl { display: inline-block; width: 4.5em; color: hsl(var(--muted-foreground)); }
        .rp-section { margin: 26px 0 10px; }
        .rp-section h4 { margin-bottom: 2px; }
        .rp-section .note { color: hsl(var(--muted-foreground)); font-size: 0.9em; margin: 0 0 10px; max-width: 72ch; }
        .rp-passage {
            background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 6px;
            padding: 10px 14px; margin: 0 0 6px; line-height: 1.6; letter-spacing: 0.02em; overflow-wrap: anywhere;
        }
        .rp-gap { text-align: center; color: hsl(var(--muted-foreground)); font-size: 0.8em; margin: 0 0 6px; }
        .rp-filter { margin: 12px 0; }
        .rp-filter input {
            background: hsl(var(--secondary)); color: hsl(var(--foreground)); border: 1px solid hsl(var(--border));
            border-radius: 6px; padding: 6px 10px; width: min(100%, 360px);
        }
        .rp-frags { width: 100%; border-collapse: collapse; }
        .rp-frags th, .rp-frags td { border-bottom: 1px solid hsl(var(--border)); padding: 6px 8px; vertical-align: top; text-align: left; }
        .rp-frags td.n, .rp-frags th.n { text-align: right; white-space: nowrap; }
        .rp-frags td.seen { white-space: nowrap; font-size: 0.85em; color: hsl(var(--muted-foreground)); }
        .rp-frags .text { overflow-wrap: anywhere; }
        @media (max-width: 640px) { .rp-frags td.seen, .rp-frags th.seen { display: none; } }
        .rp-frags td.unit { white-space: nowrap; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
        .rp-jump { font-size: 0.9em; color: hsl(var(--muted-foreground)); }
        .rp-tally { display: flex; flex-wrap: wrap; gap: 24px; }
        .rp-tally table { border-collapse: collapse; width: auto; min-width: 220px; }
        ul.rp-lede { padding-left: 1.6em; }
        .rp-tally td, .rp-tally th { border-bottom: 1px solid hsl(var(--border)); padding: 4px 10px; text-align: left; }
        .rp-tally td.n { text-align: right; }
        .rp-tall { max-height: 520px; overflow: auto; border: 1px solid hsl(var(--border)); border-radius: 6px; }
        .rp-grid { border-collapse: collapse; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 0.7em; }
        .rp-grid td, .rp-grid th { border: 1px solid hsl(var(--border)); padding: 2px 5px; white-space: nowrap; }
        .rp-grid th { color: hsl(var(--muted-foreground)); font-weight: 500; background: hsl(var(--secondary)); text-align: right; }
        details.rp-details > summary { cursor: pointer; margin: 8px 0; }
        h2.rp-series { margin-top: 44px; padding-top: 18px; border-top: 1px solid hsl(var(--border)); }
    </style>
</head>
<body>
{{.SiteHeader}}
    <main class="container page-content">
        <p class="breadcrumb"><a href="./">Did You Know?</a> › The Repeater Broadcasts</p>
        <h2>The Repeater Broadcasts</h2>
        <p class="rp-lede">Repeaters (Slivers, Panes, Spires, Monoliths and Spools) on the frontier send short hex messages to every ship nearby.
        There have been two series. The first is one long message, sent a window at a time. The second, which began on {{.S2.First}},
        uses that message as a key and carries the repeater fleet's own status reports.</p>
        <p class="rp-jump">On this page: <a href="#series2">second series</a> · <a href="#series1">first series</a> · <a href="#fragments">every first-series fragment</a></p>

        <h2 id="series2">Second series: status reports keyed on the first message</h2>
        <p class="rp-lede">Every broadcast still has the Fibonacci layer from the first series (<a href="#cipher">described below</a>). With that removed, a message is now one of three things:</p>
        <ul class="rp-lede">
            <li>a plain fragment of the first message, as before;</li>
            <li>a fragment with a position tag, such as <span class="rp-mono">[[CARRIER 0608/1225]]</span>, giving the place of its first word among the message's {{.S2.Cells}} words;</li>
            <li>a status line: <span class="rp-mono">[[CARRIER 35 35]]</span> followed by {{.S2.Side}} bytes under a second cipher.</li>
        </ul>
        <div class="rp-stats">
            <div class="rp-stat"><b>{{.S2.NStatus}}</b>status lines decoded</div>
            <div class="rp-stat"><b>{{.S2.NUnits}}</b>units named</div>
            <div class="rp-stat"><b>{{.S2.NSystems}}</b>systems heard in</div>
            <div class="rp-stat"><b>{{.S2.NTagged}}</b>tagged fragments</div>
        </div>

        <div class="rp-card">
            <h3>The key is the first message</h3>
            <p>The first message is exactly {{.S2.Cells}} words long, and {{.S2.Cells}} is {{.S2.Side}} × {{.S2.Side}}. Write the words row by row into a {{.S2.Side}} × {{.S2.Side}} grid.
            Count the characters in each column, punctuation included, and you have {{.S2.Side}} column totals. Do the same for each row and you have {{.S2.Side}} row totals.
            The position tags and the “35 35” in the header both point at this grid.</p>
            <p>A status line is {{.S2.Side}} characters of text, padded with spaces. Each byte sent is the text byte plus one column total plus one row total, modulo 256.
            The column total starts at column <i>x</i>, the row total at row <i>y</i>, and both step forward one place per character, wrapping at the end:</p>
<pre class="rp-code">for i := range 35 {
    plain[i] = sent[i] - col[(x+i) % 35] - row[(y+i) % 35]   // mod 256
}</pre>
            <p>The message doesn't say what <i>x</i> and <i>y</i> are, and we haven't found what sets them. There are only {{.S2.Cells}} pairs, so try them all:
            for every message so far, exactly one pair gives readable text.</p>
            {{with .S2.Example}}<p>Decoding the start of a real status line, sent as <span class="rp-hex">{{.Hex}}</span>, with <i>x</i> = {{.X}} and <i>y</i> = {{.Y}} (counting from 0):</p>
            <div class="rp-scroll"><table class="rp-steps">
                <tr><th>sent</th>{{range $.S2.Steps}}<td>{{.Hex}}</td>{{end}}</tr>
                <tr><th>column total</th>{{range $.S2.Steps}}<td>{{.Col}}</td>{{end}}</tr>
                <tr><th>row total</th>{{range $.S2.Steps}}<td>{{.Row}}</td>{{end}}</tr>
                <tr><th>text</th>{{range $.S2.Steps}}<td>{{.Char}}</td>{{end}}</tr>
            </table></div>{{end}}
            <details class="rp-details">
                <summary>The {{.S2.Side}} × {{.S2.Side}} word grid with its totals</summary>
                <div class="rp-tall"><table class="rp-grid">
                    <tr><th></th>{{range $i, $t := .S2.ColTotals}}<th>{{$t}}</th>{{end}}<th>row total</th></tr>
                    {{range .S2.Grid}}<tr><th>{{.N}}</th>{{range .Words}}<td>{{.}}</td>{{end}}<th>{{.Total}}</th></tr>
                    {{end}}
                </table></div>
            </details>
        </div>

        <div class="rp-card">
            <h3>What the status lines say</h3>
            <p>Nearly every line has the same shape: a unit class, a four-digit number, and what that unit is doing, for example <span class="rp-mono">PANE 0412 UNDER ATTACK</span>.
            <span class="rp-mono">ALIGNING FOR TRANSIT</span> comes with no unit or number, and one line names two units: <span class="rp-mono">SLIVER 1304 WITH PANE 1345</span>.</p>
            <div class="rp-tally">
                <table><tr><th>Unit class</th><th>Units named</th></tr>
                {{range .S2.Units}}<tr><td class="rp-mono">{{.Name}}</td><td class="n">{{.N}}</td></tr>
                {{end}}</table>
                <table><tr><th>Status</th><th>Lines</th></tr>
                {{range .S2.States}}<tr><td class="rp-mono">{{.Name}}</td><td class="n">{{.N}}</td></tr>
                {{end}}</table>
            </div>
            <p>The unit classes are the repeater ship classes, and the number is the ship's own. Since the series began, repeater ships carry names like “Repeater Pane 0412”,
            and a line about a unit arrives within seconds of that ship's battle. <span class="rp-mono">PANE 0412 UNDER ATTACK</span> was heard in Ticker at 04:07:06 UTC on 2026-12-18; a battle there with Repeater Pane 0412 in it ended at 04:07:23.</p>
            <p>A repeater also relays reports about units in other systems, and the same unit turns up in more than one system over time. So the number says which ship is reporting, not where the listener is.</p>
        </div>

        <div class="rp-card">
            <h3>The ships behind the lines</h3>
            <p>Hull and shield as seen on live ships. The four fighting classes step up by a factor of four each time. The Spool is the odd one out, with more hull than shield.</p>
            <div class="rp-tally">
                <table><tr><th>Class</th><th>Hull</th><th>Shield</th><th>Wreck holds</th></tr>
                <tr><td>Sliver</td><td class="n">100</td><td class="n">150</td><td>1 mirror facet</td></tr>
                <tr><td>Pane</td><td class="n">400</td><td class="n">600</td><td>2 mirror facets, 1 echo cell</td></tr>
                <tr><td>Spire</td><td class="n">1,600</td><td class="n">2,400</td><td>4 mirror facets, 2 echo cells</td></tr>
                <tr><td>Monolith</td><td class="n">6,400</td><td class="n">9,600</td><td>not known</td></tr>
                <tr><td>Spool</td><td class="n">600</td><td class="n">450</td><td>2 mirror facets, 1 echo cell</td></tr>
                </table>
            </div>
            <p>We have seen Monoliths in <a href="../systems/gloaming/">Gloaming</a>, and no status line has named one. Spools only ever send <span class="rp-mono">NEEDS ESCORT</span>. A sixth class, the Slab, is known from a single line,
            <span class="rp-mono">SLAB 0137 LOAD DELIVERED</span>, heard in Gloaming. We have not seen a Slab ourselves.</p>
        </div>

        <div class="rp-card">
            <h3>What we learned by fighting them</h3>
            <p>On 2026-12-19 and 20 one of our ships cleared the repeaters out of Tinsel, then Ashen Reach, and was destroyed in Shedding Crown: 60 repeaters in all.
            The broadcasts heard along the way settled several open questions, and the wider traffic heard up to 2026-12-23 added the rest.</p>
            <ol>
                <li><b>The lines report real events as they happen.</b> In Tinsel, Pane 0038 had sent <span class="rp-mono">CHECKING HOLD</span> for two days.
                It sent <span class="rp-mono">UNDER ATTACK</span> at 23:07 UTC as we attacked, and <span class="rp-mono">PANE 0373 ENGAGING</span> followed at 23:14 as a second group joined.
                Pane 0373 had been reporting from Luminous Frame the day before, so units do travel between systems.</li>
                <li><b>The ships are the transmitters.</b> Once every repeater in Tinsel was a wreck, nothing at all was heard there for seven hours, neither status lines nor fragments of the first message.
                Broadcasts started again when three new ships arrived.</li>
                <li><b>Most ships in a fight say nothing.</b> A group of three or four usually sent one or two lines between them, a fourteen-ship wave sent none, and no line has ever reported a ship lost.</li>
                <li><b>The number is a running count.</b> New ships get the next number, so a higher number is a younger ship. The highest number heard has climbed every day:
                <div class="rp-tally"><table><tr><th>Day (UTC)</th><th>Lines first heard</th><th>Highest unit number</th></tr>
                {{range .S2.Days}}<tr><td>{{.Day}}</td><td class="n">{{.Lines}}</td><td class="n rp-mono">{{.Max}}</td></tr>
                {{end}}</table></div>
                Tinsel's defenders came in that order of age: the original garrison (0036 to 0038), older ships from other systems (0368 up to the low 0800s), and ships numbered in the 0830s and 0840s that had not existed when the fight began.
                The count has since sped up: from 0833 on 2026-12-19 to 1665 on 2026-12-23, more than 800 new numbers in four days.</li>
                <li><b>A call for relief is answered.</b> In Shedding Crown (battle <span class="rp-mono">2d4fd5e1bb1f09cc417f7e661072125c</span>) eight repeaters met our ship, five more arrived 27 ticks in,
                and one of those sent <span class="rp-mono">PANE 0223 DISPATCH RELIEF</span>. A third group of five arrived at tick 59 and ended the fight ten ticks later.</li>
                <li><b>Some of the fleet hauls cargo.</b> <span class="rp-mono">CHECKING HOLD</span>, <span class="rp-mono">NEEDS ESCORT</span>, <span class="rp-mono">ALIGNING FOR TRANSIT</span> and
                <span class="rp-mono">LOAD DELIVERED</span> are about loads and movement, not combat. The delivery was announced in Gloaming, a dead-end system that holds the Threshold, a ring of mirror facets the size of a planet.
                Every repeater wreck holds mirror facets. That the loads are going to the Threshold is our reading, not something a broadcast has said.</li>
                <li><b>Spools are the ones that ask for escort.</b> Fifteen Spools have been named, and every line from a Spool is <span class="rp-mono">NEEDS ESCORT</span>. No other class has sent it.
                They move: three were heard in <a href="../systems/picket_four/">Picket Four</a> and then in <a href="../systems/mile_mark/">Mile Mark</a> 16 or 17 minutes later, and two in Picket Four and then,
                six and eight hours on, in <a href="../systems/ticker/">Ticker</a> next door. Spool numbers run from 0149 to 1588, so new Spools are being built along with the rest of the fleet.</li>
                <li><b>A unit that withdraws jumps out.</b> In <a href="../systems/tiaki/">Tiaki</a> at 04:18 UTC on 2026-12-20, <span class="rp-mono">PANE 0700 WITHDRAW</span> and <span class="rp-mono">ALIGNING FOR TRANSIT</span> arrived within the same second.
                <span class="rp-mono">WITHDRAW</span> has been heard twice and <span class="rp-mono">ALIGNING FOR TRANSIT</span> four times, never with a unit named.</li>
                <li><b>There are orders besides attack and hold.</b> <span class="rp-mono">PANE 0330 INTERCEPT</span> was heard once, in <a href="../systems/strobe/">Strobe</a> on 2026-12-15.
                <span class="rp-mono">SLIVER 1304 WITH PANE 1345</span>, heard in <a href="../systems/old_clock/">Old Clock</a> on 2026-12-22, is the only line that names two units. We read it as one ship being paired with another, and nothing else heard so far confirms that.</li>
                <li><b>A cleared system is restocked.</b> Tinsel went quiet again after our fight there on 2026-12-20. From 2026-12-22 it is occupied once more, and every unit heard there since is numbered 0928 or higher:
                ships that had not been built when we cleared it.</li>
                <li><b>Each transmission picks its own start position.</b> The same line from the same ship comes out at a different place in the grid every time it is sent. Pane 0002 sent <span class="rp-mono">CHECKING HOLD</span> at twelve different positions,
                and Sliver 1511 sent <span class="rp-mono">UNDER ATTACK</span> twice, eight seconds apart, at two. The positions do not follow the unit, the status or the system, and the words found at them in the grid spell nothing.</li>
            </ol>
        </div>

        <div class="rp-card">
            <h3>The tags confirm the order of the first message</h3>
            <p>The first message was pieced together from overlapping fragments, with no outside check on the order. The position tags are that check.
            Of the {{.S2.NTagged}} tagged fragments heard so far, {{.S2.NTagMatch}} sit at exactly the word position their tag gives in our text. Between them they cover {{.S2.NTagWords}} of the {{.S2.Cells}} words.
            The status cipher is a second check: its column and row totals come from the whole grid, and every status line decodes with them.</p>
        </div>

        <h3 id="status">Every status line</h3>
        <p class="rp-lede">Each distinct status line, oldest first, with the system it was broadcast to and the start positions that decode it. First heard {{.S2.First}}, latest {{.S2.Last}}. A line with no time was passed on by another player.</p>
        <div class="rp-filter"><input id="rp-q2" type="search" placeholder="Filter by unit, status or system…" aria-label="Filter status lines"></div>
        <div class="rp-scroll"><table class="rp-frags" id="rp-status">
            <thead><tr><th class="seen">First heard (UTC)</th><th>System</th><th>Status line / bytes sent</th><th class="n">x, y</th><th class="n">Copies</th></tr></thead>
            <tbody>
            {{range .S2.Rows}}<tr><td class="seen">{{.FirstSeen}}</td><td>{{if .System.Href}}<a href="{{.System.Href}}">{{.System.Name}}</a>{{else}}{{.System.Name}}{{end}}</td><td><div class="text rp-mono">{{.Line}}</div><div class="rp-hex">{{.Hex}}</div></td><td class="n">{{.X}}, {{.Y}}</td><td class="n">{{.Copies}}</td></tr>
            {{end}}
            </tbody>
        </table></div>

        <h3 id="tagged">Tagged fragments</h3>
        <p class="rp-lede">Fragments of the first message that came with a position tag, in grid order. The tag is the place of the fragment's first word, counted from 1.</p>
        <details class="rp-details">
            <summary>{{.S2.NTagged}} tagged fragments</summary>
            <div class="rp-scroll"><table class="rp-frags">
                <thead><tr><th class="n">Word</th><th class="n">Row, column</th><th>Text</th></tr></thead>
                <tbody>
                {{range .S2.Tagged}}<tr><td class="n">{{.Pos}}</td><td class="n">{{.Row}}, {{.Col}}</td><td><div class="text">{{.Text}}</div></td></tr>
                {{end}}
                </tbody>
            </table></div>
        </details>

        <h2 id="series1" class="rp-series">First series: the long message</h2>
        <p class="rp-lede">Each first-series broadcast is a window onto one long message, coded with a simple cipher. Decoded and pieced back together, the windows give the text below.</p>
        <div class="rp-stats">
            <div class="rp-stat"><b>{{.NFrags}}</b>distinct fragments</div>
            <div class="rp-stat"><b>{{.NCopies}}</b>copies received</div>
            <div class="rp-stat"><b>{{.NPassages}}</b>joined passages</div>
            <div class="rp-stat"><b>{{.NPlaced}}</b>placed in order</div>
        </div>

        <div class="rp-card" id="cipher">
            <h3>The cipher</h3>
            <p>Every byte of the plain text has the next Fibonacci number added to it, modulo 256, and the keystream starts again at the beginning of every message:</p>
            <p class="rp-mono">{{.Fib}}, …</p>
            <p>To decode, subtract instead. The message gives away its own key: one of its passages counts “ONE. ONE. TWO. THREE. FIVE. EIGHT. THIRTEEN” and says each number “is the sum of the two that came before it”.</p>
<pre class="rp-code">x, y := 1, 1
for i, b := range bytes {
    plain[i] = b - x      // mod 256
    x, y = y, (x+y) % 256
}</pre>
            <p>Decoding the start of a real fragment:</p>
            <div class="rp-scroll"><table class="rp-steps">
                <tr><th>hex</th>{{range .Steps}}<td>{{.Hex}}</td>{{end}}</tr>
                <tr><th>key</th>{{range .Steps}}<td>{{.Key}}</td>{{end}}</tr>
                <tr><th>text</th>{{range .Steps}}<td>{{.Char}}</td>{{end}}</tr>
            </table></div>
        </div>

        <div class="rp-card">
            <h3>Joining the fragments</h3>
            <p>A repeater doesn't send the whole message. It sends a window of about 60 characters, and over time the window shifts along the text.
            Two windows from the same stretch share a run of text: the end of one is the start of the other.
            The pieces are joined on that shared run:</p>
            <ol>
                <li>Decode every fragment, and drop any that sits wholly inside another.</li>
                <li>Find the pair where the end of one matches the start of the other for the most characters, and join them.</li>
                <li>Repeat until no pair shares at least {{.MinOverlap}} characters. A shorter match, such as one shared word, is too often a coincidence to trust.</li>
            </ol>
            {{with .Join}}<p>A real join from the current set, sharing {{.K}} characters:</p>
            <div class="rp-join">
                <div><span class="lbl">A</span>{{.APre}}<mark>{{.Shared}}</mark></div>
                <div><span class="lbl">B</span><mark>{{.Shared}}</mark>{{.BPost}}</div>
                <div><span class="lbl">joined</span>{{.APre}}<mark>{{.Shared}}</mark>{{.BPost}}</div>
            </div>{{end}}
            <p>Pieces that only touch end to end (one ends “…THE SEED TAKES A STONE AND MAKES TWO OF”, another starts “TWO MAKE FOUR…”) aren't joined automatically.
            Their order below is our reading of the text, not something the join proves.</p>
        </div>

        <h3 id="message">The message, in our best reading order</h3>
        <p class="rp-lede">Each box is one joined passage. Gaps between boxes are text nobody has received yet.
        The order is a judgment call: openings like “CARRIER OPEN” and “TO THE MIND THAT WAKES” go first, the instruction to return to the beginning goes last,
        and passages that end mid-sentence sit before the passage that seems to finish them.</p>
        {{range .Sections}}<div class="rp-section">
            <h4>{{.Title}}</h4>
            {{with .Note}}<p class="note">{{.}}</p>{{end}}
            {{range $i, $p := .Passages}}{{if $i}}<div class="rp-gap">· · ·</div>{{end}}<div class="rp-passage">{{$p}}</div>
            {{end}}
        </div>
        {{end}}
        {{if .Unplaced}}<div class="rp-section">
            <h4>Not yet placed</h4>
            <p class="note">Passages we haven't fitted into the order yet.</p>
            {{range .Unplaced}}<div class="rp-passage">{{.}}</div>
            {{end}}
        </div>{{end}}

        <h3 id="fragments">Every first-series fragment</h3>
        <p class="rp-lede">Each distinct broadcast with its decode, oldest first. “Copies” counts how many times our agents received it;
        a repeater group sends one copy per repeater present. Fragments from another player's list have no time or count.</p>
        <div class="rp-filter"><input id="rp-q" type="search" placeholder="Filter the decoded text…" aria-label="Filter fragments"></div>
        <div class="rp-scroll"><table class="rp-frags" id="rp-frags">
            <thead><tr><th class="n">#</th><th class="seen">First seen (UTC)</th><th class="n">Copies</th><th>Decoded text / hex</th></tr></thead>
            <tbody>
            {{range .Frags}}<tr><td class="n">{{.N}}</td><td class="seen">{{.FirstSeen}}</td><td class="n">{{if .Copies}}{{.Copies}}{{else}}—{{end}}</td><td><div class="text">{{.Text}}</div><div class="rp-hex">{{.Hex}}</div></td></tr>
            {{end}}
            </tbody>
        </table></div>
    </main>
    <script>
    (function () {
        var q = document.getElementById('rp-q'), rows = document.querySelectorAll('#rp-frags tbody tr');
        q.addEventListener('input', function () {
            var s = q.value.trim().toUpperCase();
            rows.forEach(function (r) { r.hidden = s !== '' && r.querySelector('.text').textContent.indexOf(s) < 0; });
        });
        var q2 = document.getElementById('rp-q2'), rows2 = document.querySelectorAll('#rp-status tbody tr');
        q2.addEventListener('input', function () {
            var s = q2.value.trim().toUpperCase();
            rows2.forEach(function (r) { r.hidden = s !== '' && r.textContent.toUpperCase().indexOf(s) < 0; });
        });
    })();
    </script>
</body>
</html>
`))

// tagFits reports whether a tagged fragment's words sit at word position pos
// (counted from 1) of the first message. A broadcast can be cut off inside
// its last word, so that word only has to be the start of ours.
func tagFits(words []string, pos int, fw []string) bool {
	n := len(fw)
	if n == 0 || pos < 1 || pos-1+n > len(words) {
		return false
	}
	at := words[pos-1 : pos-1+n]
	return slices.Equal(at[:n-1], fw[:n-1]) && strings.HasPrefix(at[n-1], fw[n-1])
}
