package main

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// tree is every file under dir with its bytes (a link with its target), so a
// test can see that a command changed nothing.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			out[path] = "-> " + target
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[path] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// start --preview is the human's view: what a session would get, the text of
// hook start --preview, and never a write. Where there is no meta it says so
// instead of laying one down, and the hook itself stays silent (D28).
func TestStartPreview(t *testing.T) {
	root := t.TempDir()
	must(t, root, "init")
	must(t, root, "start", "hn", "--by", "test")
	proj := filepath.Join(root, "hn")
	today := time.Now().Format("2006-01-02")
	write(t, filepath.Join(proj, ".omut/brief.md"), fill(today, today, ""))
	write(t, filepath.Join(proj, "src/main.py"), "print(1)\n")

	// A project, from any depth: the hook's text, and nothing written.
	sub := filepath.Join(proj, "src")
	before := tree(t, root)
	got := must(t, sub, "start", "--preview")
	want, _, err := hookRun(t, sub, "", "start", "--preview")
	if err != nil {
		t.Fatal(err)
	}
	if got != want || !strings.Contains(got, "# omut: the meta of hn") {
		t.Errorf("start --preview differs from hook start --preview:\n%s", got)
	}
	if plain, _, _ := hookRun(t, sub, "", "start"); plain != got {
		t.Errorf("start --preview differs from the hook's text:\n%s", got)
	}
	if other := must(t, sub, "start", "--preview", "--private", "--by", "x/y"); other != got {
		t.Errorf("--private and --by change the preview:\n%s", other)
	}
	if after := tree(t, root); !maps.Equal(before, after) {
		t.Errorf("start --preview changed the pack")
	}

	// In a pack: a project by name, the root, and .. from a project (.. from
	// deeper is still the project).
	if got := must(t, root, "start", "--preview", "hn"); !strings.Contains(got, "# omut: the meta of hn") {
		t.Errorf("a project by name:\n%s", got)
	}
	for _, tc := range []struct {
		dir  string
		args []string
	}{
		{root, nil},
		{proj, []string{".."}},
		{sub, []string{filepath.Join("..", "..")}},
	} {
		args := append([]string{"start", "--preview"}, tc.args...)
		if got := must(t, tc.dir, args...); !strings.Contains(got, "you are the lead") {
			t.Errorf("%v in %s:\n%s", args, tc.dir, got)
		}
	}
	if got := must(t, sub, "start", "--preview", ".."); !strings.Contains(got, "# omut: the meta of hn") {
		t.Errorf(".. from a subdirectory is the project:\n%s", got)
	}
	if _, err := omut(t, root, "start", "--preview", "nosuch"); err == nil || !strings.Contains(err.Error(), "no project nosuch") {
		t.Errorf("a project that doesn't exist: %v", err)
	}
	if _, err := omut(t, root, "start", "--preview", "hn", "x"); err == nil {
		t.Error("two projects at once must be refused")
	}

	// No meta: says so and writes nothing, in an empty directory and for a
	// directory that doesn't exist yet, which start would have created.
	empty := t.TempDir()
	for _, args := range [][]string{{"start", "--preview"}, {"start", "--preview", "new"}, {"start", "new", "--preview"}} {
		if _, err := omut(t, empty, args...); !errors.Is(err, errNoMeta) {
			t.Errorf("%v without meta: %v, want errNoMeta", args, err)
		}
	}
	if got := entries(t, empty); len(got) > 0 {
		t.Errorf("start --preview wrote: %v", got)
	}

	// The hook itself stays silent where there is no meta; its preview says so.
	if out, _, err := hookRun(t, empty, "", "start"); err != nil || out != "" {
		t.Errorf("hook start without meta: %q, %v", out, err)
	}
	if _, _, err := hookRun(t, empty, "", "start", "--preview"); !errors.Is(err, errNoMeta) {
		t.Errorf("hook start --preview without meta: %v, want errNoMeta", err)
	}
}
