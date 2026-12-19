package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"patcher/internal/apk"
	"patcher/internal/verify"
)

// Where an app that plays without a computer keeps the game files. The
// server reads them there (see its internal/gamefs).
const dataEntry = "assets/heroes-data.zip"

// saveName is the name of the save among the packed game files.
const saveName = "save-to-load.json"

// ownPort is where the server inside an app listens, its default.
const ownPort = "18080"

// offline makes the apps that need no computer from the game-files archive
// (or folder): one for phones that run 32-bit apps and, when its base is
// among the parts, one for 64-bit phones.
func offline(rules *verify.Rules, from, saveFile, outDir string) error {
	files, done, err := openGameFiles(from)
	if err != nil {
		return err
	}
	defer done()

	work, err := os.MkdirTemp("", "heroes-revival-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	game, err := takeClient(files, work)
	if err != nil {
		return err
	}
	build, err := rules.Identify(game)
	if err != nil {
		return err
	}
	fmt.Printf("Recognized: %s\n", build.Name)
	z, err := zip.OpenReader(game)
	if err != nil {
		return err
	}
	defer z.Close()

	fmt.Println("Packing the game files...")
	var save []byte
	if saveFile != "" {
		if save, err = os.ReadFile(saveFile); err != nil {
			return err
		}
		if !json.Valid(save) {
			return fmt.Errorf("%s is not a save (play export makes one)", filepath.Base(saveFile))
		}
	}
	pictures, index, err := takePictures(files, &z.Reader)
	if err != nil {
		return err
	}
	data, err := packData(files, index, save)
	if err != nil {
		return err
	}
	signer, err := ownSigner()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// The 32-bit app: the game itself, with the server as one more program.
	replace, add, err := changes(&z.Reader, build, work, "127.0.0.1", ownPort, true)
	if err != nil {
		return err
	}
	lib, _, err := findAddress(&z.Reader, build)
	if err != nil {
		return err
	}
	for _, name := range []string{"libheroes.so", "libheroes86.so"} {
		if add[path.Dir(lib)+"/"+name], err = readPart(name); err != nil {
			return err
		}
	}
	add[dataEntry] = data
	maps.Copy(add, pictures)
	if err := finish(&z.Reader, replace, add, signer, filepath.Join(outDir, "heroes-revival-32bit.apk")); err != nil {
		return err
	}

	// The 64-bit app: its own program, carrying the adapted game and the
	// game's libraries as they are.
	base, err := zip.OpenReader(filepath.Join(home(), "parts", "base-64bit.apk"))
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Println("parts/base-64bit.apk is not here: the 64-bit app was not made.")
		return nil
	}
	if err != nil {
		return err
	}
	defer base.Close()
	if replace, add, err = changes(&z.Reader, build, work, "127.0.0.1", ownPort, false); err != nil {
		return err
	}
	maps.Copy(add, pictures)
	inner, err := apk.Rebuild(&z.Reader, replace, add)
	if err != nil {
		return err
	}
	libs, err := packLibraries(&z.Reader, path.Dir(lib)+"/")
	if err != nil {
		return err
	}
	icon, err := readNamed(&z.Reader, iconEntry)
	if err != nil {
		return err
	}
	return finish(&base.Reader, map[string][]byte{iconEntry: icon}, map[string][]byte{
		dataEntry:              data,
		"assets/game.apk":      inner,
		"assets/game-libs.zip": libs,
	}, signer, filepath.Join(outDir, "heroes-revival-64bit.apk"))
}

// iconEntry is the largest picture of the app's icon, under the same name in
// the game and in the base of the 64-bit app.
const iconEntry = "res/drawable-xxxhdpi-v4/icon.png"

func readNamed(z *zip.Reader, name string) ([]byte, error) {
	for _, f := range z.File {
		if f.Name == name {
			return readEntry(f)
		}
	}
	return nil, fmt.Errorf("%s is not in the app", name)
}

// openGameFiles opens the game-files folder, or the one inside an archive.
func openGameFiles(from string) (fs.FS, func(), error) {
	info, err := os.Stat(from)
	if err != nil {
		return nil, nil, err
	}
	var files fs.FS
	done := func() {}
	if info.IsDir() {
		files = os.DirFS(from)
	} else {
		z, err := zip.OpenReader(from)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", filepath.Base(from), err)
		}
		files, done = z, func() { z.Close() }
	}
	for _, dir := range []string{".", "game-files"} {
		sub, err := fs.Sub(files, dir)
		if err != nil {
			continue
		}
		if _, err := fs.Stat(sub, "index.json"); err == nil {
			return sub, done, nil
		}
	}
	done()
	return nil, nil, fmt.Errorf("%s does not hold the game files (no index.json)", filepath.Base(from))
}

// takeClient copies the game app, and the player's own versions of its files if
// any, out of the game files.
func takeClient(files fs.FS, work string) (string, error) {
	apps, err := fs.Glob(files, "client/*.apk")
	if err != nil {
		return "", err
	}
	if len(apps) != 1 {
		return "", fmt.Errorf("the game files need exactly one game app in client (found %d)", len(apps))
	}
	names := apps
	for _, dir := range []string{"scenes", "assets"} {
		own, err := fs.Glob(files, "client/"+dir+"/*")
		if err != nil {
			return "", err
		}
		names = append(names, own...)
		if err := os.Mkdir(filepath.Join(work, dir), 0o700); err != nil {
			return "", err
		}
	}
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			return "", err
		}
		to := filepath.Join(work, filepath.FromSlash(strings.TrimPrefix(name, "client/")))
		if err := os.WriteFile(to, b, 0o600); err != nil {
			return "", err
		}
	}
	return filepath.Join(work, path.Base(apps[0])), nil
}

// takePictures takes out of the game files the pictures the game would download
// one by one when it first opens, which takes minutes. Put among the app's own
// files it finds them there. Also returns the list of files without them.
func takePictures(files fs.FS, app *zip.Reader) (map[string][]byte, []byte, error) {
	raw, err := fs.ReadFile(files, "index.json")
	if err != nil {
		return nil, nil, err
	}
	index := map[string]any{}
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, nil, fmt.Errorf("index.json: %w", err)
	}
	own := map[string]bool{}
	for _, f := range app.File {
		own[f.Name] = true
	}
	out := map[string][]byte{}
	take := func(name, stored string) (bool, error) {
		first := strings.HasPrefix(name, "enemy_") || strings.HasPrefix(name, "ch_") || strings.HasPrefix(name, "item_drop_l_")
		// A file the app has in another version must still be downloaded.
		if !first || path.Ext(name) != ".png" || path.Base(name) != name || own["assets/"+name] {
			return false, nil
		}
		b, err := fs.ReadFile(files, stored)
		out["assets/"+name] = b
		return true, err
	}
	var kept []any
	list, _ := index["files"].([]any)
	for _, item := range list {
		f, _ := item.(map[string]any)
		stored, _ := f["path"].(string)
		all, _ := f["names"].([]any)
		var left []any
		for _, n := range all {
			name, _ := n.(string)
			taken, err := take(name, stored)
			if err != nil {
				return nil, nil, err
			}
			if !taken {
				left = append(left, n)
			}
		}
		if len(all) > 0 && len(left) == 0 {
			continue
		}
		if f != nil {
			f["names"] = left
		}
		kept = append(kept, item)
	}
	index["files"] = kept
	if aliases, ok := index["aliases"].(map[string]any); ok {
		for name := range aliases {
			if _, taken := out["assets/"+name]; taken {
				delete(aliases, name)
			}
		}
	}
	raw, err = json.Marshal(index)
	return out, raw, err
}

// packData puts what the server needs in one archive. Pictures and sounds are
// compressed already, so they are only stored. Downloads that are not in the
// list of files (index) are left out. A save, if given, takes the
// place of the progress on the phone the first time the app starts.
func packData(files fs.FS, index, save []byte) ([]byte, error) {
	var listed struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if err := json.Unmarshal(index, &listed); err != nil {
		return nil, fmt.Errorf("index.json: %w", err)
	}
	downloads := map[string]bool{}
	for _, f := range listed.Files {
		downloads[f.Path] = true
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasPrefix(name, "client/") || strings.HasPrefix(name, "pending/") || name == "index.json" ||
			strings.HasPrefix(name, "download/") && !downloads[name] {
			return nil
		}
		method := zip.Deflate
		if slices.Contains([]string{".png", ".ogg", ".zip", ".dat"}, strings.ToLower(path.Ext(name))) {
			method = zip.Store
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			return err
		}
		f, err := files.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
	if err != nil {
		return nil, err
	}
	own := map[string][]byte{"index.json": index}
	if save != nil {
		own[saveName] = save
	}
	for name, b := range own {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// packLibraries puts the game's own libraries in one archive, unchanged.
func packLibraries(z *zip.Reader, folder string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, folder) || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		b, err := readEntry(f)
		if err != nil {
			return nil, err
		}
		w, err := zw.Create(path.Base(f.Name))
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readPart(name string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(home(), "parts", name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("parts/%s is missing next to patch: download the complete patcher", name)
	}
	return b, err
}

func ownSigner() (*apk.Signer, error) {
	keyPath := filepath.Join(home(), "key", "signing-key.pem")
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, err
	}
	signer, created, err := apk.LoadOrCreateSigner(keyPath)
	if err == nil && created {
		fmt.Println("Made your signing key:", keyPath, "(keep it: later versions must be signed with it)")
	}
	return signer, err
}

// finish rebuilds, signs, checks and writes an app.
func finish(from *zip.Reader, replace, add map[string][]byte, signer *apk.Signer, out string) error {
	unsigned, err := apk.Rebuild(from, replace, add)
	if err != nil {
		return fmt.Errorf("rebuilding the app: %w", err)
	}
	signed, err := apk.Sign(unsigned, signer)
	if err != nil {
		return fmt.Errorf("signing: %w", err)
	}
	if err := selfCheck(from, signed, replace, add); err != nil {
		return err
	}
	if err := os.WriteFile(out, signed, 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote %s (%d MB)\n", out, len(signed)>>20)
	return nil
}
