// Package scores keeps a small json scoreboard of finished rounds.
package scores

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Entry struct {
	World      string    `json:"world"`
	Score      int       `json:"score"`
	Correct    int       `json:"correct"`
	Asked      int       `json:"asked"`
	BestStreak int       `json:"best_streak"`
	Rank       string    `json:"rank"`
	Seed       int64     `json:"seed"`
	When       time.Time `json:"when"`
}

type Board struct {
	Entries []Entry `json:"entries"`
}

// DefaultPath is <user config dir>/atlasdrill/scores.json.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "atlasdrill", "scores.json"), nil
}

// Load reads the board. A missing file is not an error, you just get an empty board.
func Load(path string) (*Board, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Board{}, nil
	}
	if err != nil {
		return nil, err
	}
	var b Board
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (b *Board) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	// write next to the target and rename so a crash can't leave half a file
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Best returns the highest score for a world among rounds of the same length
// (asked questions), and whether there was one.
func (b *Board) Best(world string, asked int) (int, bool) {
	best, found := 0, false
	for _, e := range b.Entries {
		if e.World == world && e.Asked == asked && (!found || e.Score > best) {
			best, found = e.Score, true
		}
	}
	return best, found
}

func (b *Board) Add(e Entry) {
	b.Entries = append(b.Entries, e)
}

// Top returns up to n entries for a world (all worlds if world is ""), best first.
func (b *Board) Top(world string, n int) []Entry {
	var out []Entry
	for _, e := range b.Entries {
		if world == "" || e.World == world {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
