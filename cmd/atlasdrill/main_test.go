package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gorkem5/atlas-drill/internal/quiz"
)

func runCmd(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func TestWorlds(t *testing.T) {
	code, out, _ := runCmd(t, "", "worlds")
	if code != 0 || !strings.Contains(out, "Ashen Marches") || !strings.Contains(out, "Isle of Quill") {
		t.Errorf("code %d, out:\n%s", code, out)
	}
}

func TestShow(t *testing.T) {
	code, out, _ := runCmd(t, "", "show", "-world", "isle-of-quill", "-refs")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out, "Quillhaven") || !strings.Contains(out, "E5") {
		t.Errorf("missing gazetteer entry:\n%s", out)
	}
}

func TestUnknownWorld(t *testing.T) {
	code, _, errs := runCmd(t, "", "show", "-world", "atlantis")
	if code == 0 || !strings.Contains(errs, "atlantis") {
		t.Errorf("code %d err %q", code, errs)
	}
}

func TestPlayPerfectRun(t *testing.T) {
	const seed = 99
	const n = 6
	w, err := loadWorld("ashen-marches", "")
	if err != nil {
		t.Fatal(err)
	}
	// replay the same questions to know the answers
	gen, err := quiz.NewGenerator(w, seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	var script strings.Builder
	for i := 0; i < n; i++ {
		q := gen.Next()
		if q.Kind == quiz.Distance || q.Kind == quiz.Route {
			fmt.Fprintln(&script, q.WantNum)
		} else {
			fmt.Fprintln(&script, q.Want)
		}
	}
	board := filepath.Join(t.TempDir(), "scores.json")
	args := []string{"play", "-n", fmt.Sprint(n), "-seed", fmt.Sprint(seed), "-scores", board}
	code, out, errs := runCmd(t, script.String(), args...)
	if code != 0 {
		t.Fatalf("code %d: %s", code, errs)
	}
	if !strings.Contains(out, "6/6 correct") || !strings.Contains(out, "Royal Cartographer") {
		t.Errorf("unexpected summary:\n%s", out)
	}

	// it should be on the scoreboard now
	code, out, _ = runCmd(t, "", "scores", "-scores", board)
	if code != 0 || !strings.Contains(out, "Royal Cartographer") || !strings.Contains(out, "6/6") {
		t.Errorf("scores output:\n%s", out)
	}

	// second, worse round reports no new best
	code, out, _ = runCmd(t, "wrong\nwrong\nwrong\nwrong\nwrong\nwrong\n", args...)
	if code != 0 || strings.Contains(out, "New best") {
		t.Errorf("worse round:\n%s", out)
	}
}

func TestScoresEmpty(t *testing.T) {
	board := filepath.Join(t.TempDir(), "none.json")
	code, out, _ := runCmd(t, "", "scores", "-scores", board)
	if code != 0 || !strings.Contains(out, "No rounds") {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestUnfinishedRoundNotSaved(t *testing.T) {
	board := filepath.Join(t.TempDir(), "scores.json")
	runCmd(t, "ne\nquit\n", "play", "-n", "5", "-seed", "4", "-scores", board)
	if _, err := os.Stat(board); err == nil {
		t.Error("scoreboard file should not exist after an abandoned round")
	}
}

func TestPlayQuitEarly(t *testing.T) {
	code, out, _ := runCmd(t, "quit\n", "play", "-n", "5", "-seed", "3")
	if code != 0 || !strings.Contains(out, "0/0 correct") {
		t.Errorf("code %d out:\n%s", code, out)
	}
}

func TestPlayEOF(t *testing.T) {
	// no input at all must not hang or panic
	code, out, _ := runCmd(t, "", "play", "-n", "3", "-seed", "3")
	if code != 0 || !strings.Contains(out, "0/0 correct") {
		t.Errorf("code %d out:\n%s", code, out)
	}
}

func TestBadKinds(t *testing.T) {
	code, _, errs := runCmd(t, "", "play", "-kinds", "bogus")
	if code != 2 || !strings.Contains(errs, "bogus") {
		t.Errorf("code %d err %q", code, errs)
	}
}
