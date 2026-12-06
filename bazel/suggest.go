package bazel

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const maxSuggestions = 3

// Suggest returns up to three candidates that look like a misspelling of input,
// closest first. Matching is case-insensitive and tolerates a few edits.
func Suggest(input string, candidates []string) []string {
	in := strings.ToLower(input)
	limit := max(2, len(in)/3)

	type scored struct {
		name string
		dist int
	}
	var found []scored
	for _, c := range candidates {
		lc := strings.ToLower(c)
		if lc == in && c == input {
			continue // identical; not a typo
		}
		d := levenshtein(in, lc)
		if d <= limit || (len(in) >= 3 && strings.HasPrefix(lc, in)) {
			found = append(found, scored{c, d})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].dist != found[j].dist {
			return found[i].dist < found[j].dist
		}
		return found[i].name < found[j].name
	})

	out := make([]string, 0, maxSuggestions)
	for _, f := range found[:min(len(found), maxSuggestions)] {
		out = append(out, f.name)
	}
	return out
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// CheckArguments returns an error for each argument name that is not in known,
// with suggested spellings where one looks close. It is meant to run before
// required-argument checks so that a misspelt name is reported as such rather
// than as a missing argument.
func CheckArguments[V any](args map[string]any, known map[string]V) error {
	names := make([]string, 0, len(known))
	for k := range known {
		names = append(names, k)
	}
	slices.Sort(names)

	var problems []string
	for _, arg := range slices.Sorted(mapKeys(args)) {
		if _, ok := known[arg]; ok {
			continue
		}
		msg := fmt.Sprintf("unknown argument %q", arg)
		if s := Suggest(arg, names); len(s) > 0 {
			msg += fmt.Sprintf(" (did you mean %s?)", quoteList(s))
		}
		problems = append(problems, msg)
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s; valid arguments are %s", strings.Join(problems, "; "), quoteList(names))
}

func mapKeys(m map[string]any) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// ValidateProjectPath checks that path is an existing directory. If it is not,
// the error lists similarly named directories next to the first missing path
// component.
func ValidateProjectPath(path string) error {
	info, err := os.Stat(path)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("project_path %q is not a directory", path)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("project_path %q is not accessible: %w", path, err)
	}

	// Walk up to the nearest ancestor that exists, remembering the first
	// component below it that does not.
	clean := filepath.Clean(path)
	missing := filepath.Base(clean)
	parent := filepath.Dir(clean)
	for {
		if fi, err := os.Stat(parent); err == nil && fi.IsDir() {
			break
		}
		next := filepath.Dir(parent)
		if next == parent {
			return fmt.Errorf("project_path %q does not exist", path)
		}
		missing = filepath.Base(parent)
		parent = next
	}

	entries, err := os.ReadDir(parent)
	if err != nil {
		return fmt.Errorf("project_path %q does not exist", path)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}

	msg := fmt.Sprintf("project_path %q does not exist", path)
	if parent != filepath.Dir(clean) {
		msg += fmt.Sprintf(" (nearest existing directory is %q)", parent)
	}
	if s := Suggest(missing, dirs); len(s) > 0 {
		full := make([]string, len(s))
		for i, name := range s {
			full[i] = filepath.Join(parent, name)
		}
		msg += fmt.Sprintf("; did you mean %s?", quoteList(full))
	}
	return fmt.Errorf("%s", msg)
}

func quoteList(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, ", ")
}
