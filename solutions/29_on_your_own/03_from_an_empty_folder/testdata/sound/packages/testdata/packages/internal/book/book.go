// Package book keeps the diary of a journey: one line for each thing that happened.
package book

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Payment struct {
	Who   string
	Cents int
	What  string
}

type Book struct {
	Friends []string
	Paid    []Payment
	path    string
	size    int64 // of the whole lines in the file
}

// Open reads the diary and lets everything in it happen again.
func Open(path string) (*Book, error) {
	b := &Book{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return b, nil
	}
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(string(data)) {
		if !strings.HasSuffix(line, "\n") {
			break // Add was stopped in the middle of this line, so it never happened
		}
		b.size += int64(len(line))
		var words []string
		for word := range strings.SplitSeq(strings.TrimSuffix(line, "\n"), "\t") {
			w, err := strconv.Unquote(word)
			if err != nil {
				return nil, fmt.Errorf("%s holds a line that is not mine: %q", path, line)
			}
			words = append(words, w)
		}
		if err := b.happen(words); err != nil {
			return nil, fmt.Errorf("%s holds a line that is not mine: %w", path, err)
		}
	}
	return b, nil
}

// Add lets one more thing happen and writes it at the end of the diary.
func (b *Book) Add(words ...string) error {
	if err := b.happen(words); err != nil {
		return err
	}
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = strconv.Quote(w)
	}
	f, err := os.OpenFile(b.path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	line := strings.Join(quoted, "\t") + "\n"
	err = f.Truncate(b.size)
	if err == nil {
		_, err = f.WriteAt([]byte(line), b.size)
	}
	if err == nil {
		b.size += int64(len(line))
	}
	return errors.Join(err, f.Close())
}

func (b *Book) Index(friend string) int { return slices.Index(b.Friends, friend) }

func (b *Book) happen(words []string) error {
	switch {
	case len(words) == 2 && words[0] == "friend":
		if len(strings.Fields(words[1])) != 1 || strings.TrimSpace(words[1]) != words[1] {
			return fmt.Errorf("a name is one word, not %q", words[1])
		}
		if b.Index(words[1]) >= 0 {
			return fmt.Errorf("%s is here already", words[1])
		}
		b.Friends = append(b.Friends, words[1])
	case len(words) == 4 && words[0] == "paid":
		if b.Index(words[1]) < 0 {
			return fmt.Errorf("nobody here is called %s", words[1])
		}
		if strings.TrimSpace(words[3]) == "" || strings.ContainsAny(words[3], "\r\n") {
			return fmt.Errorf("say in one line what it was for, not %q", words[3])
		}
		cents, err := parse(words[2])
		if err != nil {
			return err
		}
		b.Paid = append(b.Paid, Payment{words[1], cents, words[3]})
	case len(words) == 1 && words[0] == "undo":
		if len(b.Paid) == 0 {
			return errors.New("nothing to take back")
		}
		b.Paid = b.Paid[:len(b.Paid)-1]
	default:
		return fmt.Errorf("what is %q", words)
	}
	return nil
}

func parse(s string) (int, error) {
	whole, part, dot := strings.Cut(s, ".")
	if dot && (len(part) == 0 || len(part) > 2) {
		return 0, fmt.Errorf("the amount %q needs one or two digits after the dot", s)
	}
	for len(part) < 2 {
		part += "0"
	}
	digits := whole + part
	if whole == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, fmt.Errorf("%q is not an amount", s)
	}
	cents, err := strconv.Atoi(digits)
	if err != nil || cents == 0 || cents > 1000000 {
		return 0, fmt.Errorf("the amount %q is not from 0.01 to 10000", s)
	}
	return cents, nil
}
