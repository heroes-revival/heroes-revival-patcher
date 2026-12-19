# Step by step guide for players

From nothing to the first battle, without a computer on afterwards. The computer is only needed to make the app.

**You need**

- a computer with 64-bit Windows, macOS or Linux, about 8 GB of memory and 4 GB of free disk space;
- a phone with Android 8 or newer (64-bit) or Android 7 or newer (32-bit), with about 2 GB free. No phone? See
  [Playing on the computer](#playing-on-the-computer);
- your `heroes-game-files.zip`. **This project does not include it and cannot tell you where to get it**:
  [what it holds](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/game-files.md).

## 1. Download the patcher

Open [Releases](https://github.com/heroes-revival/heroes-revival-patcher/releases), find the newest one and, under *Assets*, take the file for your computer:

| Computer | File |
|---|---|
| Windows | `patch-windows-amd64.zip` |
| Mac with an Apple chip (M1 or newer) | `patch-darwin-arm64.zip` |
| Mac with an Intel chip | `patch-darwin-amd64.zip` |
| Linux | `patch-linux-amd64.zip` |

"Source code" is not what you want.

## 2. Make a folder

Extract the zip to a new folder, for example `heroes` in your documents, and put `heroes-game-files.zip` in it
**without extracting it**:

```
heroes/
├─ patch.exe                  (patch on macOS and Linux)
├─ rules/
├─ parts/
├─ heroes-game-files.zip
└─ README.md, LICENSE, docs/
```

## 3. Open a terminal in the folder

- **Windows:** open the folder, click the address bar at the top, type `cmd` and press Enter. A black window opens.
- **macOS:** in Finder, right-click the folder and choose *Services > New Terminal at Folder*.
- **Linux:** right-click inside the folder and choose *Open in Terminal*.

## 4. Make the app

Type this and press Enter:

| Windows | macOS and Linux |
|---|---|
| `.\patch offline heroes-game-files.zip` | `./patch offline heroes-game-files.zip` |

It takes from a few seconds to a few minutes and ends like this:

```
Recognized: Android 1.0.52
Packing the game files...
Made your signing key: ...signing-key.pem (keep it: later versions must be signed with it)
Wrote ...heroes-revival-32bit.apk (587 MB)
Wrote ...heroes-revival-64bit.apk (591 MB)
```

| If instead | Do this |
|---|---|
| Windows shows "Windows protected your PC" | *More info > Run anyway*. The program is not signed by a company |
| macOS says it cannot check the program | Run `xattr -d com.apple.quarantine patch` in the same terminal, then try again |
| `Permission denied` (macOS, Linux) | Run `chmod +x patch`, then try again |
| `'.\patch' is not recognized` | The terminal is in another folder: go back to step 3 |
| `does not hold the game files` | The zip is not the right one: it must hold a `game-files` folder with `index.json` |
| It stops without a message, or speaks of memory | Close other programs: it needs about 4 GB of memory for a moment |

**Keep the folder `key`** that appeared. You need it to [update](#updating) without losing your progress. Do not share it.

## 5. Copy the app to the phone

Both apps are in the folder `output`. Take **`heroes-revival-64bit.apk`** if your phone is from the last few years. Phones
with an older, 32-bit Android need `heroes-revival-32bit.apk`; if you choose the wrong one, the phone only says it is not
compatible and nothing breaks.

Connect the phone with a cable, choose *File transfer* on the phone and copy the file to `Download`. A cloud
drive or a messaging app that accepts 600 MB works too.

## 6. Install it

1. Going to use the 32-bit app and still have the original game? Uninstall the original first. Its data is deleted.
2. On the phone, open *Files* (or *My files*), then *Downloads*, and tap the app.
3. **Android blocks it at first. This is expected** for any app from outside the store. Tap **Settings**, turn on
   **Allow from this source** and go back.
4. Tap **Install**. If Play Protect says it does not know the app, choose **More details > Install anyway**.
5. Afterwards you can turn *Allow from this source* off and delete the `.apk` from the phone.

More messages and what they mean: [Installing on the phone](../README.md#installing-on-the-phone).

## 7. First start

1. Open **Heroes Revival**. The first time it prepares its files; leave it open.
2. Read the terms and decide whether to accept them. They are the original game's.
3. "Downloading game files..." shows for a moment. Nothing comes from the internet: the files are inside the app.
4. Tap **START**. The opening video plays; its first 6 seconds have no sound.
5. The tutorial begins: a guided battle, your first team and a free egg. After it, the map opens.

There is no save button: every action is saved at once, on the phone.

## Updating

Make the new app with the **same `key` folder** (extract the new patcher over the old folder, or copy `key` to the
new one) and install it over the old app, without uninstalling. Your progress stays.

**Uninstalling the app or clearing its data deletes your progress.** So does moving to another phone: there is no tested way yet to
take the save out of the app.

## Changing your account, or bringing it from the computer

Cards, level and currencies can be changed only with the server on a computer, in its
[trainer](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/trainer.md). Then take that account to the phone:

1. Close `play` on the computer. In its folder, run `.\play export my-save.json` (`./play` on macOS and Linux).
2. Copy `my-save.json` to the patcher's folder and run `.\patch offline heroes-game-files.zip my-save.json`
   (`./patch` on macOS and Linux).
3. Install the new app over the old one and open it. It starts with that account.

It replaces the progress on the phone, once. Do not share the app made this way: your account is inside.

## Playing on the computer

- **Simplest:** install [LDPlayer 9](https://github.com/heroes-revival/heroes-revival-server/blob/main/docs/status.md#ldplayer-settings-that-worked) with the settings listed there and drag
  `heroes-revival-32bit.apk` onto its window. The 64-bit app does not work on it.
- **With the server on the computer too**, to use the trainer and change the settings: follow the
  [server's README](https://github.com/heroes-revival/heroes-revival-server#what-you-need).

## Something went wrong?

Open an issue in the [patcher](https://github.com/heroes-revival/heroes-revival-patcher/issues) (making or installing the app) or in the [server](https://github.com/heroes-revival/heroes-revival-server/issues)
(something in the game), with the phone's model, its Android version, which app you used, what you did and what
you saw. **Never attach the app, the game files or the key.**
