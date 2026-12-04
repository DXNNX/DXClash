# DXClash

Copyright (c) 2026 DXNNX. All rights reserved. See [LICENSE](LICENSE).

Clash of Clans farming bot for MuMu Player and BlueStacks, written in Go.
It finds bases that meet your loot minimums, plays a recorded attack with
the army you configure, and stops once your storages are full.

<img src="assets/icon/dxclash.svg" width="96" alt="DXClash">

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
| `internal/ui` | Fyne window: the Main and Attack Settings tabs |
| `internal/bot` | Attack loop, base search, percentage monitor, end-of-attack detection |
| `internal/attack` | The army model: troops, siege, heroes and spells by bar slot, compiled into taps |
| `internal/game` | Reads enemy loot, your storages, the destruction percentage and the Return Home button |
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
