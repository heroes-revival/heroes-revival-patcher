# Heroes Revival — Patcher

A small tool that turns **your own copy** of the game into an app that works again. It can make:

- **an app that plays by itself**, with the server inside: no computer, no internet. One file for 64-bit
  phones and one for 32-bit phones;
- **an app that talks to a server on your computer**, for people who want to study or change how the
  game's server works (developer mode).

> **First time here?** Follow the **[step by step guide](docs/player-guide.md)**, from the download to the first battle.
>
> **Finished, not maintained.** There is no support, and issues and pull requests are closed. You are free to copy
> the project ("fork"), change it and share your version. See [CONTRIBUTING.md](CONTRIBUTING.md).

## The projects

| Project | What it is | For whom |
|---|---|---|
| **heroes-revival-patcher** (this one) | **Start here to play.** Turns your copy of the game into an app that works again | Players |
| [heroes-revival-server](https://github.com/heroes-revival/heroes-revival-server) | Plays the part of the old servers. Already inside the apps the patcher makes; run it on a computer to change settings, use the trainer or develop | Curious players, developers |
| [heroes-revival-app64](https://github.com/heroes-revival/heroes-revival-app64) | The translator that lets the 32-bit game run on 64-bit phones. Already inside the patcher | Developers |
| [Documentation index](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/README.md) | How the game, its server and their requests work | Curious players, developers |

None of them includes the game or its files.

## What works today

| | |
|---|---|
| ✅ Works | App for **64-bit phones**, without a computer. Tried on a POCO X7 Pro, a phone that refuses the original game |
| ✅ Works | App for 32-bit phones, without a computer: tried on the LDPlayer 9 emulator only |
| ✅ Works | App for a server on the computer: Xiaomi Mi 9T Pro (Android 11) and LDPlayer 9 ([settings that worked](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/status.md#ldplayer-settings-that-worked)) |
| 🟡 Not tried | Other phones and emulators. |
| ❌ Does not work | iPhone |
| ❌ Not included | The game. You need your own copy of the Android app and [its game files](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/game-files.md). [Where can I get them?](docs/get-the-game-files.md) |

## Play without a computer

You need a computer only once, to make the app: 64-bit Windows, macOS or Linux, 8 GB of memory and 4 GB of free disk space.
This is the short version; the [step by step guide](docs/player-guide.md) explains every click.

1. Get the patcher for your system from [Releases](https://github.com/heroes-revival/heroes-revival-patcher/releases) and
   extract it to a folder. Keep `patch`, `rules` and `parts` together.
2. Put your `heroes-game-files.zip` in the same folder (a `game-files` folder works too).
3. Open a terminal there and run:

   ```
   .\patch offline heroes-game-files.zip
   ```

   On macOS and Linux write `./patch` instead of `.\patch`, here and in the other examples.

4. Two apps appear in `output`:

   | File | For |
   |---|---|
   | `heroes-revival-64bit.apk` | Most recent phones (64-bit, Android 8 or newer) |
   | `heroes-revival-32bit.apk` | Older phones and emulators that run 32-bit apps (Android 7 or newer) |

   Not sure? Try the 64-bit one first.
5. Copy the file to the phone and [install it](#installing-on-the-phone). Each app has about 600 MB and needs about
   as much again on the phone after it is installed.

Everything is inside: the game works in airplane mode, and your progress stays on the phone. **Uninstalling
the app or clearing its data deletes your progress.**

### Bring your progress from the computer

Played with the server on the computer, or changed your account in its
[trainer](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/trainer.md)? Put that account inside the app:

```
play export my-save.json                                  (in the server's folder, with play closed)
patch offline heroes-game-files.zip my-save.json
```

Install the result over the app you already have, or as a new one. The first time it opens, it loads that save **in
place of the progress on the phone** (which is kept as a backup inside the app). It is loaded only once, so what you play
afterwards is safe.

## Installing on the phone

Android does not let you install apps from outside the store until you allow it. This is expected:

1. Copy the `.apk` to the phone and open it in the phone's file manager.
2. Android says that, for your security, it cannot install unknown apps from this source. Tap
   **Settings** and turn on **Allow from this source** for the app you opened the file with, then go back.
   The menu is usually also under *Settings > Apps > Special access > Install unknown apps*.
3. Tap **Install**. If Play Protect warns that it does not know the app, open **More details** and choose
   **Install anyway**. It warns because the app was signed by you, not by a company in the store.
4. When it is installed, you can turn **Allow from this source** off again.

Names change a little between phone makers. Only do this with an app you made yourself or got from someone
you trust.

| Message | What to do |
|---|---|
| "App not installed", "conflicts with an existing package" | An app with the same name but another signature is there: the original game, or one made with another [signing key](#your-signing-key). Uninstall it first (this deletes its data) |
| "Not compatible with your phone" | Use the other file: 64-bit instead of 32-bit, or the opposite |
| "Not enough space" | Free about 1.5 GB |

## Developer mode: server on the computer

Use this to watch the server's log, change its settings or rules, or use the trainer. Put `patch` (with its `rules`
folder) next to the **[server](https://github.com/heroes-revival/heroes-revival-server)**'s `play`: the first time `play` starts, it runs the
patcher and writes `app/heroes-revival.apk`. The server's README covers the whole setup. By hand:

```
patch check your-game.apk                                  is this a version the patcher knows?
patch your-game.apk http://192.168.0.20:18080              writes output/heroes-revival.apk
patch -out my-game.apk your-game.apk http://192.168.0.20:18080
```

This makes the 32-bit app only: 64-bit phones use the app with the server inside.

## Your signing key

Android only updates an app when the new file is signed with the same key as the old one. The patcher makes
that key **once**, the first time it runs, in `key/signing-key.pem`, and uses it every time after that.

- **Keep the `key` folder**, and copy it along if you move the patcher. Without it you must uninstall the app, and lose
  the progress on the phone, to install a newer one.
- **Do not share it.** Whoever has it can make an app that your phone takes for yours.
- Everybody has a different key, so an app made by you does not update one made by someone else.

## What it changes in the game

1. The patcher checks that your file is a version it knows, by its fingerprint.
2. It adds a tiny library that answers "where is the old server?" with the new address. The
   game's own program library is not touched; every file not listed here is copied byte for byte:
   - the library whose place the new one takes is kept under another name and still loaded;
   - the app is called "Heroes Revival" and fills long screens, so buttons at the bottom are not cut off;
   - on Android emulators for PCs, the same added library corrects drawing errors that leave the game
     with black areas and missing texts (tried on LDPlayer). On phones it does nothing;
   - eight story scenes that the game would draw half off the screen are put in its middle, and the black
     bars around all fifteen reach the edges of long screens;
   - the loading text says that game files are being downloaded;
   - the social network button of the first screen is made invisible (its service is gone). Only its
     picture and text are removed, so touching that spot may still react;
   - your own versions of files, if you have any: story scenes (`pro_NNNN.zip`) in a folder `scenes`, and any other file
     of the app's `assets` in a folder `assets`, both next to your game's `.apk`.
3. The app with the server inside also carries the game files (the battle pictures among the game's own, so that it does
   not spend minutes downloading them when it first opens), and starts the server together with the game.
4. The 64-bit app is made from `parts/base-64bit.apk`, which comes from [its own project](https://github.com/heroes-revival/heroes-revival-app64).
   It carries your adapted game and runs it through a translator. The game's icon is copied from your app.
5. The result is signed with your key.

The patcher never changes your original file and never downloads anything. The app made for a computer or a 32-bit
phone takes the place of the original game, so **the original must be uninstalled first**. The 64-bit one is
installed beside it.

## Building it yourself

Install [Go](https://go.dev/dl/) 1.23 or newer, then:

```
go test ./...
go build -o patch ./cmd/patch        (on Windows: -o patch.exe)
```

To make apps that play without a computer you also need the `parts` folder. Take it from a release, or build it with
[heroes-revival-app64](https://github.com/heroes-revival/heroes-revival-app64).

The added library is included ready to use (`internal/redirect/redirect.bin`), with its source
in `internal/redirect/src`. `build.sh` there makes it again after a change; only that needs a C compiler (clang).

## Legal and copyright

- **Unofficial fan project, with no commercial purpose.** It is not affiliated with, authorized, endorsed or sponsored by
  the original game's developers, publisher or rights holders.
- **The game is not here.** This repository has no part of it. The patcher works only on a copy that the player already has, on the player's own computer, and never sends it anywhere. The game, its characters, names, pictures, music and texts belong to their
  respective owners. All trademarks belong to their owners and, where they appear, only say what the software works with.
- **The license below covers only this project's own code.** It gives no rights over the game. Please do not share the
  game, its files or an app that has the game inside, and follow the laws of your country.
- **No warranty.** The software is provided as it is; you use it at your own risk.

## License

GNU General Public License, version 3 or later (see [LICENSE](LICENSE)). In plain words: anyone may use,
study, change and share this code, and anyone who shares a changed version must share its source code
under the same license. That keeps the project open for good.
