# Plan

What the patcher needs to do, in order. Each step is tried on an emulator before any real phone.

| Step | What | Status |
|---|---|---|
| 1 | Recognize the player's copy by its fingerprint and find the server address | Done |
| 2 | Send the game's calls to the new server without changing the game's program library | Done: an added library answers the lookup of the old server's name |
| 3 | Confirm on a device that *all* the game's requests reach the new server | Done on an emulator and a phone: start, downloads, login, battles, arena |
| 4 | Rebuild the app with the changed library and sign it with a key made on the player's computer | Done: every other entry copied raw, old signature dropped, uncompressed entries aligned on 4 bytes, APK Signature Scheme v2 (checked with Android's own apksigner) |
| 5 | Quiet the advertising and analytics libraries built into the game, so the adapted game sends nothing to third parties | To do |
| 6 | One-command flow with clear messages, and a test on a clean install | Done (`patch <app> <address>`, and the server's `play` runs it) |
| 7 | Fill long screens, a clearer download message, no social network button | Done |
| 8 | Correct drawing on PC emulators: black areas, missing texts, a crash | Done on LDPlayer (`internal/redirect/src/display.c`): title, map, menus, battles and scenes |
| 9 | Put the story scenes made for another layout in the middle of the screen | Done (`internal/scenes`): seen on LDPlayer, not on a phone yet |
| 10 | An app with the server inside (`patch offline`) | Done (`cmd/patch/offline.go`, `internal/redirect/src/server.c`). 64-bit: tried on a POCO X7 Pro. 32-bit: tried on LDPlayer, not on a phone yet |
| 11 | The player's own save and own versions of the app's files go inside | Done |

## Notes for whoever continues

- The game stops at a "new version is available" message, without a single request, when its program
  library differs by even one byte. So that file is never changed. A new signature, other libraries, the
  manifest and the pictures can change.
- The server address is kept there as plain text. The patcher reads the server name from it (the rules
  hold only its fingerprint) and gives it to the added library.
- Story scenes (`assets/pro_NNNN.zip`: layout `.AGS`, pictures `.RHG`) are drawn around the middle of the
  screen. Eight of the fifteen in the app count from their top left corner and have no `bound_rectangle`
  object, so they came out half a screen too far right and down. `internal/scenes` moves them and adds
  that object. Every page of a scene has two black bars, plain areas 256 high, which do not reach the edges of long
  screens; they are made longer in all fifteen. The texts of the eight are pictures in
  Japanese. A translated archive can be put in a `scenes` folder next to the game's `.apk`; none is included,
  because it would hold parts of the game.
- The added library works because the game looks names up with `getaddrinfo`, and Android searches the
  libraries an app loads in order: ours takes the place of the first one. It only answers for that name.
- Android limits apps from before 2017 to a screen ratio of 1.86. The `android.max_aspect` setting lifts it.
- Downloads (pictures and data) go to whatever address the server announces, so they follow the server
  without any extra patching.
- The game targets Android 7 (API 24). Android 15 refuses to install apps targeting anything older than
  that, so the game is right at the limit. If a future Android raises the limit, the patcher may also
  need to update that number, which changes some behaviour and must be tested.
- The game only exists as a 32-bit app. For 64-bit phones the patcher does not convert it: it puts the player's
  adapted game, unchanged game libraries and game files inside a 64-bit app that has a translator
  (heroes-revival-app64).
- In the 32-bit app with the server inside, the added library starts `libheroes.so` (the server, an ordinary
  program despite its name: Android only lets an app run programs kept among its libraries) and waits for it to answer.
  On emulators with a PC processor it starts `libheroes86.so` first. Its messages go to `files/server/server.txt`
  in the app's own storage.
- The game files are one archive inside the app, `assets/heroes-data.zip`, stored without compression so that
  the server reads them from there without extracting anything.
- Only the v2 signature is written. Android 7 and newer check it; older versions would need the v1
  (JAR) signature too. Android's `apksigner verify` therefore needs `--min-sdk-version 24` to pass.
- The signing key is a 2048-bit RSA key with a self-signed certificate, kept in `key/signing-key.pem`.
