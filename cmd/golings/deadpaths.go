package main

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var trees = []string{"exercises", "solutions", "drills"}

// pathName finds 03_loops, 03_loops/02 and 03_loops/02_range_int/HINTS.md, all
// with or without exercises/ in front. The first group is what stands before:
// 10_000 and the end of a longer path do not look like a name.
var (
	pathName   = regexp.MustCompile(`(^|[^\w./-])((?:\.\.?/)*(?:(exercises|solutions|drills)/)?([0-9]{2}_[a-z]\w*)((?:/[\w.-]+)*))`)
	numbered   = regexp.MustCompile(`^[0-9]{2}_`)
	numberOnly = regexp.MustCompile(`^[0-9]{2}(_\w+)?$`)
	lastName   = regexp.MustCompile(`.*([0-9]{2}_[a-z]\w*)`)
	fileEnding = regexp.MustCompile(`^\.\w`)
)

// chaptersIn returns the exercises of each chapter, by the name of the chapter.
func chaptersIn(root string) (map[string][]string, error) {
	numberedDirs := func(dir string) ([]string, error) {
		entries, err := os.ReadDir(dir)
		var names []string
		for _, e := range entries {
			if e.IsDir() && numbered.MatchString(e.Name()) {
				names = append(names, e.Name())
			}
		}
		return names, err
	}
	top := filepath.Join(root, "exercises")
	names, err := numberedDirs(top)
	if err != nil {
		return nil, err
	}
	chapters := map[string][]string{}
	for _, chapter := range names {
		if chapters[chapter], err = numberedDirs(filepath.Join(top, chapter)); err != nil {
			return nil, err
		}
	}
	return chapters, nil
}

// proseOf returns what a reader sees as text: the whole line of a document, and
// only the comment in code.
func proseOf(file, line string) string {
	if strings.HasSuffix(file, ".md") {
		return line
	}
	if t := strings.TrimSpace(line); strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*") {
		return line
	}
	_, comment, _ := strings.Cut(line, "//")
	return comment
}

// movedTo says where an exercise with the same idea is now, when there is one.
func movedTo(name string, chapters map[string][]string) string {
	var found []string
	for chapter, names := range chapters {
		for _, n := range names {
			if n[3:] == name[3:] {
				found = append(found, chapter+"/"+n)
			}
		}
	}
	if len(found) != 1 {
		return ""
	}
	return " (there is " + found[0] + ")"
}

// deadPaths returns the names in one file that no chapter and no exercise has,
// with their line.
func deadPaths(root, file, text string, chapters map[string][]string) []string {
	var own []string
	if current != nil {
		own = []string{current.name}
	} else if parts := strings.Split(file, "/"); len(parts) > 1 && slices.Contains(trees, parts[0]) && chapters[parts[1]] != nil {
		own = parts[1:2]
	}
	var problems []string
	for i, raw := range strings.Split(text, "\n") {
		line := proseOf(file, strings.TrimSuffix(raw, "\r"))
		found := pathName.FindAllStringSubmatchIndex(line, -1)
		group := func(m []int, n int) string {
			if m[2*n] < 0 {
				return ""
			}
			return line[m[2*n]:m[2*n+1]]
		}
		// A name alone belongs to this chapter or to one that the same line names.
		near := slices.Clone(own)
		for _, m := range found {
			if chapters[group(m, 4)] != nil {
				near = append(near, group(m, 4))
			}
		}
		if len(near) == 0 {
			near = slices.Sorted(maps.Keys(chapters))
		}
		for _, m := range found {
			whole, tree, first, tail := group(m, 2), group(m, 3), group(m, 4), group(m, 5)
			// A file such as 01_create.sql.
			if tail == "" && fileEnding.MatchString(line[m[1]:]) {
				continue
			}
			path := strings.FieldsFunc(strings.TrimRight(tail, "."), func(r rune) bool { return r == '/' })
			chapter, exercise := "", ""
			if chapters[first] == nil {
				for _, c := range near {
					if slices.Contains(chapters[c], first) {
						chapter, exercise = c, first
						break
					}
				}
			} else {
				chapter = first
				if len(path) > 0 && numberOnly.MatchString(path[0]) {
					at := slices.IndexFunc(chapters[first], func(n string) bool { return n == path[0] || n[:2] == path[0] })
					if at < 0 {
						chapter = ""
					} else {
						exercise = chapters[first][at]
					}
					path = path[1:]
				}
			}
			in := trees
			if tree != "" {
				in = []string{tree}
			}
			exists := func(tree string) bool {
				top := []string{root, tree, chapter, exercise}
				if current != nil && chapter == current.name {
					top = []string{root, current.dir(), tree, exercise}
				}
				_, err := os.Stat(filepath.Join(append(top, path...)...))
				return err == nil
			}
			if chapter != "" && (len(path) == 0 || slices.ContainsFunc(in, exists)) {
				continue
			}
			name := strings.TrimRight(whole, ".")
			problems = append(problems, fmt.Sprintf("%s:%d: %s does not exist%s", file, i+1, name, movedTo(lastName.FindStringSubmatch(name)[1], chapters)))
		}
	}
	return problems
}

// verifyPaths checks that every exercise that a guide, a README, a header, a
// hint, an answer or a key names exists. Renumbering a chapter breaks such names.
func verifyPaths(only string) error {
	chapters, err := chaptersIn(root)
	if err != nil {
		return err
	}
	if current != nil { // a text in a pack may name the core too
		own, err := exercises("exercises")
		if err != nil {
			return err
		}
		for _, dir := range own {
			chapters[current.name] = append(chapters[current.name], name(dir))
		}
	}
	var files []string
	collect := func(dir, prefix string) error {
		if _, err := os.Stat(dir); err != nil {
			return nil // a tree that is not there names nothing
		}
		return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			slash := filepath.ToSlash(path)
			if err != nil || d.IsDir() || !strings.HasPrefix(slash, prefix) {
				return err
			}
			if ext := filepath.Ext(slash); ext == ".md" || ext == ".go" {
				files = append(files, slash)
			}
			return nil
		})
	}
	for _, tree := range trees {
		if err := collect(tree, tree+"/"+only); err != nil {
			return err
		}
	}
	if len(files) == 0 {
		return fmt.Errorf("no chapter or exercise starts with %q", only)
	}
	if only == "" {
		if err := collect("guides", ""); err != nil {
			return err
		}
		if err := collect("README.md", ""); err != nil {
			return err
		}
	}
	dead := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		for _, p := range deadPaths(root, filepath.ToSlash(inRepo(file)), string(data), chapters) {
			dead++
			fmt.Println("PATHS ", p)
		}
	}
	fmt.Printf("\n%d names of exercises do not exist, in %d files\n", dead, len(files))
	if dead > 0 {
		return fmt.Errorf("%d names of exercises do not exist", dead)
	}
	return nil
}
