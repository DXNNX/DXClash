# DXClash

Copyright (c) 2026 DXNNX. All rights reserved. See [LICENSE](LICENSE).

Clash of Clans farming bot for MuMu Player and BlueStacks, written in Go.
It finds bases that meet your loot minimums, plays a recorded attack with
the army you configure, and stops once your storages are full. Updated for
new COC UI and request daily star bonus.

<img src="assets/icon/dxclash.svg" width="96" alt="DXClash">

## Requirements

### To run it

| | |
|---|---|
| Windows | 10 or 11, 64-bit |
| Emulator | MuMu Player or BlueStacks, set to **1920x1080** landscape |
| Emulator setting | ADB debugging enabled |
| Game | Clash of Clans installed in the emulator and logged in |
| Disk | ~55 MB for the unpacked folder |
| Network | only for the update check; the bot itself works offline |

Nothing else has to be installed. `adb` and Tesseract OCR ship inside the
release folder.

### To build it

| | |
|---|---|
| Go | 1.26 or later |
| C compiler | gcc on `PATH` (MinGW), required by Fyne |
| Tesseract-OCR | to copy into the build; see the Build section |
| objdump, strip | optional (MinGW); without them the whole Tesseract folder ships, debug symbols and all |
| Python | only to regenerate the icon with the scripts in `tools/` |

## Setup

### 1. Unpack the release

Download `DXClash-vX.Y.Z-windows-amd64.zip` from
[Releases](https://github.com/DXNNX/DXClash/releases), extract it to a
folder of its own, and keep the contents together. `DXClash.exe` looks for
`adb.exe` and the `tesseract\` folder next to itself, so a shortcut to the
exe is fine but moving the exe out on its own is not: ADB calls and every
OCR read fail without them.

Windows SmartScreen will warn about an unsigned executable the first time.

### 2. Install an emulator

MuMu Player or BlueStacks. The bot connects over ADB on the ports those
emulators expose:

| Emulator | Port(s) tried |
|---|---|
| MuMu Player | `127.0.0.1:7555` |
| BlueStacks | `127.0.0.1:5555`, `5556`, `5557`, `5558` |

Any already-connected `localhost:` or `emulator-` device is picked up
instead, so a non-standard port still works if you run `adb connect`
yourself first.

### 3. Set the emulator to 1920x1080

**This is not optional.** The bot taps fixed positions on a 1920x1080
landscape screen and reads the loot numbers from fixed spots on it. At any
other resolution it taps empty space and reads nothing.

### 4. Enable ADB debugging

The emulator does not accept connections until you turn this on.

- **MuMu Player**: Settings, then enable ADB.
- **BlueStacks**: Settings > Advanced > Enable ADB debugging, then restart
  BlueStacks. Some versions still need `adb connect 127.0.0.1:5555` run by
  hand once.

### 5. Connect

Start the emulator and Clash of Clans, then open `DXClash.exe` and pick
your emulator from the dropdown. The indicator turns green and reads
`Connected to ...` with the device address. If it stays red, the dialog
lists what to check; the bot log at
`%APPDATA%\DXClash\` records every ADB command and its reply.

<img src="assets/screenshots/main-tab.png" width="520" alt="The Main tab, with the emulator connected and the attack counters at zero">

### 6. Build the army in-game

The bot picks cards by their position in the deployment bar, not by what
they hold, so your army has to sit in the order it expects: troops first,
then the siege machine, then heroes, then spells, left to right.

Then set **Troop Types**, **Use Siege Machine** and **Hero Count** in the
Attack Settings tab to match the army you actually built. Get these wrong
and the bot drops the wrong card.

### 7. Set your loot thresholds

**Min Gold / Elixir / Dark Elixir** decide which bases are worth attacking;
anything below is skipped. **Max** values decide when to stop: the bot
halts once a checked storage reaches its maximum, and unchecked storages
are ignored. Most people set the maximums to their storage capacity.

<img src="assets/screenshots/attack-settings.png" width="520" alt="The Attack Settings tab: loot minimums, army composition and storage maximums">

### 8. Wall upgrades, if you want them

Tick **Enable Wall Upgrades** and the bot spends what it farmed on walls
once your storages are full, buying at the **Target Wall Cost** you set.
Leave it off and it simply stops when the storages fill.

<img src="assets/screenshots/wall-upgrades.png" width="520" alt="The lower half of the Attack Settings tab, showing the wall upgrade options">

### 9. Start

Click **Start Bot**. Every loop reads the screen before it acts, so the
village, a scouting screen, a battle already running, a reward screen or
the end of an attack are all fine places to start from: the bot clears
what is up and joins the cycle where it stands.

Wall upgrades work from screenshots of the village and the builder menu,
so leave the home village fully zoomed in when that option is on.

Settings are saved to `%APPDATA%\DXClash\dxclash_settings.json`.

## Build

Requirements: Go 1.26+, gcc on `PATH` (MinGW, needed by Fyne) and
Tesseract-OCR. Run:

```powershell
.\build.ps1
```

Every path in the build is relative to the checkout:

| What | Where it is taken from |
|---|---|
| adb.exe and its DLLs | `third_party\adb\` (override with `$env:ADB_SRC`) |
| Tesseract | `third_party\tesseract\`, then `$env:TESSERACT_SRC`, then `%ProgramFiles%\Tesseract-OCR` |
| Icon of the executable | `rsrc_windows_amd64.syso`, built by `tools\make_syso.py` |

The output is `dist\`: `DXClash.exe`, the adb files and a trimmed
`tesseract\` folder (~55 MB in all). Ship the whole folder. `dist\` is
rebuilt from scratch on every run.

Tesseract is cut down to the DLLs `tesseract.exe` actually imports,
stripped of debug symbols, and shipped with English data plus
`tessdata\configs\`: the wall search needs the `tsv` output mode, and
without that config file Tesseract silently drops to plain text and reads
nothing. The build fails if either check does not pass.

## Running

Open `DXClash.exe` for the window, or run it headless:

```
DXClash.exe --bot H minGold minElixir minDark maxGold maxElixir maxDark [troops] [siege 0|1] [taps]
```

Settings live in `%APPDATA%\DXClash\dxclash_settings.json`.

## Updates

On startup the window asks GitHub for the highest version tag. If it is
newer than the running build, a dialog shows what changed and offers to
open that tag's page in your browser; **Later** dismisses it and the bot
carries on. A machine with no network, or one where the check fails for
any other reason, starts as usual and the reason goes to the log.

The check reads **tags, not releases**. Every version is pushed as an
annotated tag, while publishing a release is a manual step that can be
forgotten, and the app must not go quiet when one is missing. The tag's
annotation is the changelog the dialog shows, so each tag is written with
a description of what changed in it.

The request carries nothing but the version being run, so the check cannot
identify who is asking.

Builds take their version from the git tag, so the comparison only works
on a build made by `build.ps1` from a tagged checkout.

The Info tab carries the same check behind a button, which answers either
way, along with the version, a link to this repository and the Discord
handle.

<img src="assets/screenshots/info-tab.png" width="520" alt="The Info tab: version, a GitHub button, the Discord handle and a Check for Updates button">

## Attack settings

| Setting | What it does |
|---|---|
| Min Gold / Elixir / Dark Elixir | A base is attacked only when it offers at least this much |
| Max Gold / Elixir / Dark Elixir | The bot stops when a checked storage reaches this value; unchecked storages are ignored |
| Troop Types | How many troop cards the army carries, 1 to 3 |
| Taps per Troop | How long each troop type is deployed for |
| Use Siege Machine | Whether the army carries a siege machine |
| Hero Count | How many heroes go in, dropped right to left |
| Wall upgrades | Spends gold and elixir on walls at the target price once the storages are full |

The deployment bar holds nine cards. Three troop types, a siege machine,
four heroes and two spells is ten, so with three troop types either the
siege machine or a spell has to go.

## Layout

| Path | What it does |
|---|---|
| `main.go` | Opens the window, or runs headless with `--bot` |
| `internal/ui` | Fyne window: the Main, Attack Settings and Info tabs, the status line and the log window |
| `internal/bot` | Attack loop, base search, percentage monitor, end-of-attack detection, the screen check each loop starts with |
| `internal/attack` | The army model: troops, siege, heroes and spells by bar slot, compiled into taps |
| `internal/game` | Reads enemy loot, your storages, the destruction percentage, the Return Home button, and names the screen the bot is on |
| `internal/wall` | Wall upgrades from the builder menu |
| `internal/adb` | adb discovery, device selection, taps, swipes, screenshots |
| `internal/ocr`, `internal/vision` | Digit templates and Tesseract; image processing in pure Go |
| `internal/text` | Every string literal of the app |
| `assets/` | Attacks (`attacks/*.json`), digit templates and the icon, embedded in the exe |
| `tools/` | `make_icon.py` renders the icon, `make_syso.py` turns it into the exe resource |

To change an attack without rebuilding, drop `assets/attacks/default.json`
next to the exe; it overrides the embedded copy.

## Attacks

An attack is an army, not a recording. `assets/attacks/default.json`
declares the deployment bar, what each slot holds, and the order the cards
are visited:

```json
{
  "bar":  { "y": 955, "slots": [197, 350, 503, 656, 809, 962, 1115, 1268, 1421] },
  "army": [ { "slot": 1, "kind": "troop" }, { "slot": 2, "kind": "siege" } ],
  "steps": [ { "slot": 1, "deploy": [ { "type": "tap", "x": 907, "y": 272 } ] } ]
}
```

The recorded slots are mapped onto the bar your configured army actually
shows, so adding a troop type or dropping the siege machine moves every
card to its right. The recorded troop drops are shared out between the
troop cards: each takes a contiguous stretch of the walk around the base
and taps it `Taps per Troop` times.

## Reading the screen

Numbers are read with digit templates first and Tesseract only as a
fallback; on a corpus of 80 captured screens the templates read all 240
amounts correctly while Tesseract missed 35 of them.

The end of an attack is detected by looking for the green Return Home
button every 10 seconds: its colour is checked first, then the word is
confirmed with OCR.

## Trademarks and terms

Clash of Clans is a trademark of Supercell Oy. DXClash is an independent,
unofficial project and is not affiliated with, endorsed by or sponsored by
Supercell. The name is used here only to say what the software works with.

Supercell's terms of service prohibit third-party automation, and accounts
that use it can be banned.

No account running DXClash has been banned so far, across more than
10,000 attacks. That is a track record, not a guarantee: bans are often issued in
batches and can land well after the activity that caused them. The risk is
yours.

The source is published so you can read what the software does before you
run it. It is not open source: see [LICENSE](LICENSE), which reserves all
rights.
