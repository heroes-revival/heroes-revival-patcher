// Package verify recognizes the player's copy of the game by its fingerprint
// (SHA-256), using the list in rules/known-builds.json. The list holds only
// numbers and settings, never game content.
package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Build describes one known version of the game.
type Build struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	// The address written in the game, whose calls are sent to the player's
	// server. Only its fingerprint and length are kept here; the patcher finds
	// the text in the game itself.
	AddressSHA256 string `json:"server_address_sha256"`
	AddressLength int    `json:"server_address_length"`
	// The library whose place the redirect library takes, and the new name of
	// the original, which is kept and still loaded. Same length.
	StandIn string `json:"stand_in_library"`
	Moved   string `json:"moved_library"`
	// The longest screen the game may fill (height divided by width).
	MaxScreenRatio float32 `json:"max_screen_ratio"`
	// Texts changed in the game's text file.
	TextFile string            `json:"text_file"`
	Texts    map[string]string `json:"texts"`
	// Areas made see-through in the game's pictures: left, top, width, height.
	ClearAreas map[string][][4]int `json:"clear_picture_areas"`
	// Story scenes, to be centred when the game would draw them out of place
	// and given black bars that fill long screens.
	Scenes []string `json:"scenes"`
}

// Rules is the list of known builds.
type Rules struct {
	Builds []Build `json:"builds"`
}

// LoadRules reads the list of known builds.
func LoadRules(name string) (*Rules, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var r Rules
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &r, nil
}

// Fingerprint returns the SHA-256 and size of a file.
func Fingerprint(name string) (string, int64, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Identify finds which known build a file is.
func (r *Rules) Identify(name string) (*Build, error) {
	sum, size, err := Fingerprint(name)
	if err != nil {
		return nil, err
	}
	for i := range r.Builds {
		if r.Builds[i].SHA256 == sum && r.Builds[i].Size == size {
			return &r.Builds[i], nil
		}
	}
	return nil, fmt.Errorf("this file is not a version the patcher knows (fingerprint %s); it may be a different version or damaged", sum)
}
