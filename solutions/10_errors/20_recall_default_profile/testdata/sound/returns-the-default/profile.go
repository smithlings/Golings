// Sound: a function returns the default profile, so nothing of the damaged one can be left over.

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
		p = standard()
		return p, save(path, p)
	}
	if err != nil {
		return Profile{}, fmt.Errorf("start: %w", err)
	}
	if damage := read(data, &p); damage != nil {
		p = standard()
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

// standard is the profile of somebody who has not chosen anything.
func standard() Profile {
	return Profile{Theme: "light", FontSize: 12}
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
