// patch adapts your own copy of the game so it talks to your Heroes Revival
// server instead of the old official servers.
//
//	patch check <game.apk>                         say whether the file is a known version
//	patch <game.apk> http://192.168.0.20:18090       write the adapted game
//	patch -out my.apk <game.apk> http://192.168.0.20:18090
//	patch offline <heroes-game-files.zip>           write apps that play without a computer
//	patch offline <heroes-game-files.zip> save.json the same, starting with this save
package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"

	"patcher/internal/address"
	"patcher/internal/apk"
	"patcher/internal/manifest"
	"patcher/internal/pictures"
	"patcher/internal/redirect"
	"patcher/internal/scenes"
	"patcher/internal/texts"
	"patcher/internal/verify"
)

// appName is the name under the icon.
const appName = "Heroes Revival"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Could not continue:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	rules, err := verify.LoadRules(rulesPath())
	if err != nil {
		return err
	}
	if len(args) == 2 && args[0] == "check" {
		return check(rules, args[1])
	}
	if (len(args) == 2 || len(args) == 3) && args[0] == "offline" {
		save := ""
		if len(args) == 3 {
			save = args[2]
		}
		return offline(rules, args[1], save, filepath.Join(home(), "output"))
	}
	out := ""
	if len(args) == 4 && args[0] == "-out" {
		out, args = args[1], args[2:]
	}
	if len(args) == 2 {
		if out == "" {
			out = filepath.Join(home(), "output", "heroes-revival.apk")
		}
		return write(rules, args[0], args[1], out)
	}
	return fmt.Errorf("usage: patch <game.apk> http://<server address>:<port>   or   patch offline <heroes-game-files.zip> [save.json]   or   patch check <game.apk>")
}

// write makes the adapted game: its calls sent to the player's server, a few
// comfort changes, rebuilt and signed with the player's own key.
func write(rules *verify.Rules, apkPath, server, out string) error {
	host, port, err := address.Parse(server)
	if err != nil {
		return err
	}
	build, err := rules.Identify(apkPath)
	if err != nil {
		return err
	}
	fmt.Printf("Recognized: %s\n", build.Name)
	z, err := zip.OpenReader(apkPath)
	if err != nil {
		return err
	}
	defer z.Close()
	replace, add, err := changes(&z.Reader, build, filepath.Dir(apkPath), host, port, false)
	if err != nil {
		return err
	}
	unsigned, err := apk.Rebuild(&z.Reader, replace, add)
	if err != nil {
		return fmt.Errorf("rebuilding the app: %w", err)
	}
	signer, err := ownSigner()
	if err != nil {
		return err
	}
	signed, err := apk.Sign(unsigned, signer)
	if err != nil {
		return fmt.Errorf("signing: %w", err)
	}
	if err := selfCheck(&z.Reader, signed, replace, add); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, signed, 0o644); err != nil {
		return err
	}
	fmt.Printf("The game will talk to http://%s.\nWrote %s\n", net.JoinHostPort(host, port), out)
	fmt.Println("Uninstall the original game, then install this file (its data on the device is lost either way).")
	fmt.Println("Over a game made earlier with the same signing key, just install it: nothing is lost.")
	return nil
}

// changes works out the files of the app to replace and to add. The folder own
// may hold the player's versions of some: story scenes in own/scenes and any
// other file of the app's assets in own/assets. The game's
// own program library is only read: the game stops at a "new version" message
// when that file is different.
func changes(z *zip.Reader, build *verify.Build, own, host, port string, inside bool) (replace, add map[string][]byte, err error) {
	lib, original, err := findAddress(z, build)
	if err != nil {
		return nil, nil, err
	}
	name, _, err := address.Parse(original)
	if err != nil {
		return nil, nil, err
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		files[f.Name] = f
	}
	replace, add = map[string][]byte{}, map[string][]byte{}
	edit := func(name string, change func([]byte) ([]byte, error)) error {
		f := files[name]
		if f == nil {
			return fmt.Errorf("%s is not in the app", name)
		}
		data, err := readEntry(f)
		if err == nil {
			data, err = change(data)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		replace[name] = data
		return nil
	}

	folder := path.Dir(lib) + "/"
	err = edit(folder+build.StandIn, func(old []byte) ([]byte, error) {
		moved, err := redirect.Rename(old, build.StandIn, build.Moved)
		if err != nil {
			return nil, err
		}
		add[folder+build.Moved] = moved
		return redirect.Library(build.StandIn, build.Moved, name, host, port, inside)
	})
	if err != nil {
		return nil, nil, err
	}
	if build.MaxScreenRatio > 0 {
		err := edit("AndroidManifest.xml", func(old []byte) ([]byte, error) {
			named, err := manifest.Rename(old, appName)
			if err != nil {
				return nil, err
			}
			return manifest.FillScreen(named, build.MaxScreenRatio)
		})
		if err != nil {
			return nil, nil, err
		}
	}
	if len(build.Texts) > 0 {
		err := edit(build.TextFile, func(old []byte) ([]byte, error) { return texts.Replace(old, build.Texts) })
		if err != nil {
			return nil, nil, err
		}
	}
	for name, areas := range build.ClearAreas {
		err := edit(name, func(old []byte) ([]byte, error) { return pictures.Clear(old, areas) })
		if err != nil {
			return nil, nil, err
		}
	}
	for _, name := range build.Scenes {
		err := edit(name, func(old []byte) ([]byte, error) {
			// The player's own version of a scene, for example translated.
			scene, err := os.ReadFile(filepath.Join(own, "scenes", path.Base(name)))
			if err == nil {
				fmt.Println("Using your own version of", path.Base(name))
				old = scene
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
			return scenes.CentreArchive(old)
		})
		if err != nil {
			return nil, nil, err
		}
	}
	mine, err := filepath.Glob(filepath.Join(own, "assets", "*"))
	if err != nil {
		return nil, nil, err
	}
	for _, file := range mine {
		name := "assets/" + filepath.Base(file)
		if files[name] == nil {
			return nil, nil, fmt.Errorf("%s: the app has no file with this name to replace", file)
		}
		if replace[name], err = os.ReadFile(file); err != nil {
			return nil, nil, err
		}
		fmt.Println("Using your own version of", filepath.Base(file))
	}
	if _, touched := replace[lib]; touched {
		return nil, nil, fmt.Errorf("the rules would change %s, and the game would not start", lib)
	}
	return replace, add, nil
}

// findAddress finds the one library holding the server address.
func findAddress(z *zip.Reader, build *verify.Build) (lib, original string, err error) {
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		b, err := readEntry(f)
		if err != nil {
			return "", "", err
		}
		for _, a := range address.Locate(b, build.AddressLength, build.AddressSHA256) {
			if lib != "" {
				return "", "", fmt.Errorf("the server address is in more than one place; this copy cannot be patched safely")
			}
			lib, original = f.Name, a
		}
	}
	if lib == "" {
		return "", "", fmt.Errorf("the server address was not found in the game")
	}
	return lib, original, nil
}

// selfCheck reopens the result and confirms it holds exactly the planned
// changes: every other file of the app is the same as before.
func selfCheck(before *zip.Reader, app []byte, replace, add map[string][]byte) error {
	z, err := zip.NewReader(bytes.NewReader(app), int64(len(app)))
	if err != nil {
		return fmt.Errorf("the written app cannot be read back: %w", err)
	}
	old := map[string]*zip.File{}
	for _, f := range before.File {
		old[f.Name] = f
	}
	planned := 0
	for _, f := range z.File {
		want, ok := replace[f.Name]
		if !ok {
			want, ok = add[f.Name]
		}
		if ok {
			planned++
			got, err := readEntry(f)
			if err != nil {
				return err
			}
			if !bytes.Equal(got, want) {
				return fmt.Errorf("%s was not written correctly", f.Name)
			}
			continue
		}
		if o := old[f.Name]; o == nil || o.CRC32 != f.CRC32 || o.UncompressedSize64 != f.UncompressedSize64 {
			return fmt.Errorf("%s changed without being planned", f.Name)
		}
	}
	if planned != len(replace)+len(add) {
		return fmt.Errorf("the written app lost a file")
	}
	return nil
}

func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// check tries every change without writing anything.
func check(rules *verify.Rules, apkPath string) error {
	build, err := rules.Identify(apkPath)
	if err != nil {
		return err
	}
	fmt.Printf("Recognized: %s\n", build.Name)
	z, err := zip.OpenReader(apkPath)
	if err != nil {
		return err
	}
	defer z.Close()
	if _, _, err := changes(&z.Reader, build, filepath.Dir(apkPath), "127.0.0.1", "80", false); err != nil {
		return err
	}
	fmt.Println("This copy can be patched.")
	return nil
}

// home is the folder of the program (the current folder under "go run").
func home() string {
	if h := os.Getenv("REVIVAL_HOME"); h != "" {
		return h // inside an app the program lives in a folder it cannot write
	}
	if exe, err := os.Executable(); err == nil && !strings.Contains(exe, "go-build") {
		return filepath.Dir(exe)
	}
	return "."
}

// rulesPath looks for rules/known-builds.json next to the program, then in the current folder.
func rulesPath() string {
	if h := os.Getenv("REVIVAL_HOME"); h != "" {
		return filepath.Join(h, "rules", "known-builds.json")
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "rules", "known-builds.json")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join("rules", "known-builds.json")
}
