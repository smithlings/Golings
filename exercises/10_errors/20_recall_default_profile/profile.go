// I AM NOT DONE

// An editor keeps the font and the colours of its user in a file. When the file is damaged,
// the editor resets it, says so, and goes on.
//
// The users write: "It says that my profile was reset. I start it again, and it says that
// again. It does so every time, and the letters are so small that I cannot see them."
//
// Done when:
//
//   - Start(path) returns the Profile from the file.
//   - When there is no file yet, Start returns the default profile, Theme "light" and
//     FontSize 12, writes it to the file, and returns no error.
//   - When the file is not JSON, the theme is neither "light" nor "dark", or the size is not
//     between 6 and 72, Start does the same, but returns ErrReset with it, and the reason. The
//     next Start is fine.
//   - When the file cannot be read or written for another reason, that error comes back.
package defaultprofile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// ErrReset says that the profile was damaged and is now the default one.
var ErrReset = errors.New("your profile was damaged and has been reset")

// Profile is how the editor looks.
type Profile struct {
	Theme    string `json:"theme"`
	FontSize int    `json:"font_size"`
}

// Start returns the profile for this session.
func Start(path string) (Profile, error) {
	var p Profile
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		reset(&p)
		return p, save(path, p)
	}
	if err != nil {
		return Profile{}, fmt.Errorf("start: %w", err)
	}
	if damage := read(data, &p); damage != nil {
		reset(&p)
		if err := save(path, p); err != nil {
			return Profile{}, err
		}
		return p, fmt.Errorf("%w: %w", ErrReset, damage)
	}
	return p, nil
}

// read fills p from data and says what is wrong with it.
func read(data []byte, p *Profile) error {
	if err := json.Unmarshal(data, p); err != nil {
		return err
	}
	if p.Theme != "light" && p.Theme != "dark" {
		return fmt.Errorf("unknown theme %q", p.Theme)
	}
	if p.FontSize < 6 || p.FontSize > 72 {
		return fmt.Errorf("font size %d is not between 6 and 72", p.FontSize)
	}
	return nil
}

// reset makes p the default profile.
func reset(p *Profile) {
	p = &Profile{Theme: "light", FontSize: 12}
}

func save(path string, p Profile) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("save the profile: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("save the profile: %w", err)
	}
	return nil
}
