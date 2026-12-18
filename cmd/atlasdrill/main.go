package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Gorkem5/atlas-drill/internal/quiz"
	"github.com/Gorkem5/atlas-drill/internal/world"
	"github.com/Gorkem5/atlas-drill/maps"
)

const usage = `atlasdrill - practice reading maps of invented worlds

usage:
  atlasdrill play   [-world name | -map file] [-n 10] [-seed N] [-kinds bearing,ref,...]
  atlasdrill show   [-world name | -map file] [-refs]
  atlasdrill worlds
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errw io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errw, usage)
		return 2
	}
	switch args[0] {
	case "play":
		return cmdPlay(args[1:], in, out, errw)
	case "show":
		return cmdShow(args[1:], out, errw)
	case "worlds":
		return cmdWorlds(out, errw)
	case "-h", "--help", "help":
		fmt.Fprint(out, usage)
		return 0
	}
	fmt.Fprintf(errw, "unknown command %q\n\n%s", args[0], usage)
	return 2
}

const defaultWorld = "ashen-marches"

func loadWorld(name, path string) (*world.World, error) {
	var r io.Reader
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	} else {
		f, err := maps.FS.Open(name + ".map")
		if err != nil {
			return nil, fmt.Errorf("no built in world called %q (try `atlasdrill worlds`)", name)
		}
		defer f.Close()
		r = f
	}
	return world.Parse(r)
}

func cmdWorlds(out, errw io.Writer) int {
	entries, err := maps.FS.ReadDir(".")
	if err != nil {
		fmt.Fprintln(errw, err)
		return 1
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".map")
		w, err := loadWorld(name, "")
		if err != nil {
			fmt.Fprintf(errw, "%s: %v\n", name, err)
			continue
		}
		fmt.Fprintf(out, "%-16s %s (%dx%d, %d places)\n", name, w.Name, w.Width(), w.Height(), len(w.Places))
	}
	return 0
}

func cmdShow(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	fs.SetOutput(errw)
	name := fs.String("world", defaultWorld, "built in world name")
	path := fs.String("map", "", "path to a world file")
	refs := fs.Bool("refs", false, "list grid references in the key")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	w, err := loadWorld(*name, *path)
	if err != nil {
		fmt.Fprintln(errw, err)
		return 1
	}
	fmt.Fprintf(out, "%s\n\n%s\n%s", w.Name, w.Render(), w.Key(*refs))
	return 0
}

func cmdPlay(args []string, in io.Reader, out, errw io.Writer) int {
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	fs.SetOutput(errw)
	name := fs.String("world", defaultWorld, "built in world name")
	path := fs.String("map", "", "path to a world file")
	n := fs.Int("n", 10, "number of questions")
	seed := fs.Int64("seed", 0, "random seed, 0 picks one from the clock")
	kindsFlag := fs.String("kinds", "", "comma separated question kinds (default all)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *n <= 0 {
		fmt.Fprintln(errw, "-n must be positive")
		return 2
	}

	w, err := loadWorld(*name, *path)
	if err != nil {
		fmt.Fprintln(errw, err)
		return 1
	}
	var kinds []quiz.Kind
	if *kindsFlag != "" {
		kinds, err = quiz.ParseKinds(*kindsFlag)
		if err != nil {
			fmt.Fprintln(errw, err)
			return 2
		}
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()%1000000 + 1
	}
	gen, err := quiz.NewGenerator(w, *seed, kinds)
	if err != nil {
		fmt.Fprintln(errw, err)
		return 1
	}

	fmt.Fprintf(out, "%s\n\n%s\n%s\n", w.Name, w.Render(), w.Key(false))
	fmt.Fprintf(out, "%d questions, seed %d. Type 'map' to see the map again, 'quit' to stop.\n\n", *n, *seed)

	reader := bufio.NewReader(in)
	var sess quiz.Session
	for i := 1; i <= *n; i++ {
		q := gen.Next()
		fmt.Fprintf(out, "[%d/%d] %s\n> ", i, *n, q.Prompt)

		line, ok := readAnswer(reader, out, w)
		if !ok {
			break
		}
		res := q.Check(line)
		pts := sess.Record(res)
		fmt.Fprintf(out, "  %s (+%d)", res.Feedback, pts)
		if sess.Streak >= 2 {
			fmt.Fprintf(out, "  streak x%d", sess.Streak)
		}
		fmt.Fprint(out, "\n\n")
	}

	fmt.Fprintf(out, "%d/%d correct, %d points. Best streak %d. Rank: %s\n",
		sess.Correct, sess.Asked, sess.Total, sess.Best, quiz.Rank(sess.Total, sess.Asked))
	return 0
}

// readAnswer reads one line, handling the 'map' command. ok is false when the
// player quits or input runs out.
func readAnswer(r *bufio.Reader, out io.Writer, w *world.World) (string, bool) {
	for {
		line, err := r.ReadString('\n')
		line = strings.TrimSpace(line)
		if err != nil && line == "" {
			return "", false
		}
		switch strings.ToLower(line) {
		case "quit", "exit":
			return "", false
		case "map":
			fmt.Fprintf(out, "\n%s\n%s> ", w.Render(), w.Key(false))
			continue
		}
		return line, true
	}
}
