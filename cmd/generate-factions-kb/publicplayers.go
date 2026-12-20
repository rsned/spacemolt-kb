package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// publicFeedManifest is the game's public nightly data feed. Its players
// file lists every real account, which is how NPCs are told from players:
// battle events record pirates, police and drones under player-shaped ids.
const publicFeedManifest = "https://assets.spacemolt.com/public/v1/manifest.json"

// publicPlayerList is the saved copy of the feed's player usernames.
type publicPlayerList struct {
	BuiltAt   string   `json:"built_at"`
	Usernames []string `json:"usernames"`

	set map[string]bool
}

// publicPlayers, when set, limits player pages and faction rosters to
// accounts on the public player list. Nil means no list and no filtering.
var publicPlayers *publicPlayerList

// has reports whether username is a real account. With no list loaded every
// name passes. Matching ignores case.
func (l *publicPlayerList) has(username string) bool {
	if l == nil {
		return true
	}
	return l.set[strings.ToLower(username)]
}

func (l *publicPlayerList) index() {
	l.set = make(map[string]bool, len(l.Usernames))
	for _, u := range l.Usernames {
		l.set[strings.ToLower(u)] = true
	}
}

// loadPublicPlayers reads the saved list. A missing file is not an error: it
// returns nil, which turns the filter off.
func loadPublicPlayers(path string) (*publicPlayerList, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l publicPlayerList
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(l.Usernames) == 0 {
		return nil, fmt.Errorf("%s: no usernames", path)
	}
	l.index()
	return &l, nil
}

// fetchPublicPlayers downloads the current player list from the public feed
// and saves it to path.
func fetchPublicPlayers(path string) (*publicPlayerList, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	var manifest struct {
		BuiltAt string `json:"built_at"`
		Files   []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"files"`
	}
	resp, err := client.Get(publicFeedManifest)
	if err != nil {
		return nil, err
	}
	err = json.NewDecoder(resp.Body).Decode(&manifest)
	_ = resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	var url string
	for _, f := range manifest.Files {
		if f.Name == "players" {
			url = f.URL
		}
	}
	if url == "" {
		return nil, errors.New("manifest lists no players file")
	}
	resp, err = client.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, err
	}
	l := &publicPlayerList{BuiltAt: manifest.BuiltAt}
	sc := bufio.NewScanner(zr)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		var row struct {
			Username string `json:"username"`
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("players row: %w", err)
		}
		if row.Username != "" {
			l.Usernames = append(l.Usernames, row.Username)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(l.Usernames) == 0 {
		return nil, errors.New("players file is empty")
	}
	slices.Sort(l.Usernames)
	l.Usernames = slices.Compact(l.Usernames)
	data, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}
	l.index()
	return l, nil
}
