package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// changelogURL is the patch notes page. The site's changelog.md is a stub
// without the notes, so the HTML pages have to be read.
const changelogURL = "https://spacemolt.com/changelog"

// pagePause spaces out page requests.
const pagePause = time.Second

// maxPages stops a runaway read if -since names a version that never existed.
const maxPages = 100

type release struct {
	Version, Date string
	Notes         []string
}

var (
	releaseRE = regexp.MustCompile(`(?s)<article[^>]*\bid="v(\d+(?:\.\d+)+)"[^>]*>(.*?)</article>`)
	dateRE    = regexp.MustCompile(`(?s)_releaseDate"[^>]*>(.*?)</span>`)
	noteRE    = regexp.MustCompile(`(?s)<li[^>]*_releaseNote"[^>]*>(.*?)</li>`)
	tagRE     = regexp.MustCompile(`<[^>]*>`)

	// combatRE matches notes that may change a battle simulation. It is wide
	// on purpose: skipping a note by eye is cheap, missing one is not.
	combatRE = regexp.MustCompile(`(?i)\b(combat|battles?|damage|weapons?|guns?|armou?r|shields?|hulls?|resist\w*|harden\w*|hit chance|rolls?|dodge|accuracy|tracking|crit\w*|stances?|brac(?:e|ing)|evad\w*|reflect\w*|bypass\w*|lasers?|beams?|railguns?|missiles?|torpedo\w*|autocannons?|plasma|ammo|magazines?|reload\w*|starter|empire bonus\w*|skills?|stack(?:s|ing)?|modules?|ships?|speed|regen\w*|recharge|repair\w*)\b`)
)

// parseChangelog reads the releases on one changelog page, newest first.
func parseChangelog(page string) []release {
	var out []release
	for _, m := range releaseRE.FindAllStringSubmatch(page, -1) {
		r := release{Version: m[1]}
		if d := dateRE.FindStringSubmatch(m[2]); d != nil {
			r.Date = plain(d[1])
		}
		for _, n := range noteRE.FindAllStringSubmatch(m[2], -1) {
			r.Notes = append(r.Notes, plain(n[1]))
		}
		out = append(out, r)
	}
	return out
}

func plain(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(s, ""))), " ")
}

// compareVersions orders versions by number, so 0.99.0 < 0.100.0.
func compareVersions(a, b string) int {
	return slices.Compare(versionParts(a), versionParts(b))
}

func versionParts(v string) []int {
	var out []int
	for p := range strings.SplitSeq(strings.TrimPrefix(v, "v"), ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			n = -1
		}
		out = append(out, n)
	}
	return out
}

// releasesSince reads pages from fetch until it reaches a release no newer
// than since, and returns the newer ones, newest first.
func releasesSince(since string, fetch func(page int) (string, error)) ([]release, error) {
	var out []release
	seen := map[string]bool{}
	for page := 1; page <= maxPages; page++ {
		body, err := fetch(page)
		if err != nil {
			return nil, err
		}
		rels := parseChangelog(body)
		if len(rels) == 0 {
			return nil, fmt.Errorf("page %d has no releases; the site's layout may have changed (see releaseRE in changelog.go)", page)
		}
		for _, r := range rels {
			if compareVersions(r.Version, since) <= 0 {
				return out, nil
			}
			if len(r.Notes) == 0 {
				return nil, fmt.Errorf("v%s has no notes; the site's layout may have changed (see noteRE in changelog.go)", r.Version)
			}
			if !seen[r.Version] { // a release during the read shifts the pages
				seen[r.Version] = true
				out = append(out, r)
			}
		}
	}
	return nil, fmt.Errorf("read %d pages without reaching v%s", maxPages, since)
}

func fetchPage(page int) (string, error) {
	if page > 1 {
		time.Sleep(pagePause)
	}
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(fmt.Sprintf("%s?page=%d", changelogURL, page))
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("changelog page %d: %s", page, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func runChangelog(args []string) error {
	fs := flag.NewFlagSet("changelog", flag.ExitOnError)
	since := fs.String("since", "", "last version already covered, e.g. 0.801.1 (game_version in the newest rules file)")
	all := fs.Bool("all", false, "print every note, not only the ones that mention combat")
	_ = fs.Parse(args) // ExitOnError
	if *since == "" {
		return errors.New("-since is required")
	}
	if slices.Contains(versionParts(*since), -1) {
		return fmt.Errorf("-since %q is not a version like 0.801.1", *since)
	}
	rels, err := releasesSince(*since, fetchPage)
	if err != nil {
		return err
	}
	shown := 0
	for _, r := range slices.Backward(rels) {
		notes := r.Notes
		if !*all {
			notes = slices.DeleteFunc(slices.Clone(notes), func(n string) bool { return !combatRE.MatchString(n) })
		}
		if len(notes) == 0 {
			continue
		}
		fmt.Printf("v%s (%s)\n", r.Version, r.Date)
		for _, n := range notes {
			fmt.Printf("  - %s\n", n)
			shown++
		}
	}
	fmt.Printf("\n%d releases since v%s, %d notes shown\n", len(rels), strings.TrimPrefix(*since, "v"), shown)
	return nil
}
