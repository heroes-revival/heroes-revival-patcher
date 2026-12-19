package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestOpenGameFiles(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := openGameFiles(dir); err == nil {
		t.Error("accepted a folder without game files")
	}
	file := filepath.Join(dir, "files.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"game-files/index.json", "game-files/download/a.png"} {
		w, _ := zw.Create(name)
		w.Write([]byte("x"))
	}
	zw.Close()
	if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	files, done, err := openGameFiles(file)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	if _, err := fs.Stat(files, "download/a.png"); err != nil {
		t.Error(err)
	}
}

func TestPackData(t *testing.T) {
	files := fstest.MapFS{}
	for _, name := range []string{"tables/a.dat", "download/a.png", "download/unlisted.png", "client/game.apk", "pending/b.png"} {
		files[name] = &fstest.MapFile{Data: []byte("invented " + name)}
	}
	index := `{"files":[{"path":"download/a.png"}]}`
	files["index.json"] = &fstest.MapFile{Data: []byte("an older list")}
	data, err := packData(files, []byte(index), []byte("invented save-to-load.json"))
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 4 { // neither the game's app, the pending files nor the unlisted one
		t.Fatalf("%d files packed", len(z.File))
	}
	for _, f := range z.File {
		want := "invented " + f.Name
		if f.Name == "index.json" {
			want = index
		}
		if b, err := readEntry(f); err != nil || string(b) != want {
			t.Error(f.Name, err)
		}
	}
}

func TestTakeClient(t *testing.T) {
	files := fstest.MapFS{"client/scenes/pro_0001.zip": {Data: []byte("s")}, "client/assets/a.png": {Data: []byte("p")}}
	if _, err := takeClient(files, t.TempDir()); err == nil {
		t.Error("accepted no game app")
	}
	files["client/game.apk"] = &fstest.MapFile{Data: []byte("g")}
	work := t.TempDir()
	game, err := takeClient(files, work)
	if err != nil || filepath.Base(game) != "game.apk" {
		t.Fatal(game, err)
	}
	for _, name := range []string{"scenes/pro_0001.zip", "assets/a.png"} {
		if _, err := os.Stat(filepath.Join(work, name)); err != nil {
			t.Error(err)
		}
	}
}

func TestTakePictures(t *testing.T) {
	files := fstest.MapFS{"index.json": {Data: []byte(`{"schema":"s","files":[
		{"path":"download/enemy_0001.png","names":["enemy_0001.png","enemy_0002.png"]},
		{"path":"download/enemy_0003.png","names":["enemy_0003.png"]},
		{"path":"download/card_0001.png","md5":"m","names":["card_0001.png"]}],
		"aliases":{"enemy_0002.png":"download/enemy_0001.png","card_0002.png":"download/card_0001.png"}}`)}}
	for _, n := range []string{"enemy_0001", "enemy_0003", "card_0001"} {
		files["download/"+n+".png"] = &fstest.MapFile{Data: []byte(n)}
	}
	app := &zip.Reader{File: []*zip.File{{FileHeader: zip.FileHeader{Name: "assets/enemy_0003.png"}}}}
	pictures, index, err := takePictures(files, app)
	if err != nil {
		t.Fatal(err)
	}
	if len(pictures) != 2 || string(pictures["assets/enemy_0001.png"]) != "enemy_0001" || string(pictures["assets/enemy_0002.png"]) != "enemy_0001" {
		t.Errorf("took %q", pictures)
	}
	want := `{"aliases":{"card_0002.png":"download/card_0001.png"},"files":[{"names":["enemy_0003.png"],"path":"download/enemy_0003.png"},` +
		`{"md5":"m","names":["card_0001.png"],"path":"download/card_0001.png"}],"schema":"s"}`
	if string(index) != want {
		t.Errorf("list is now %s", index)
	}
}
