# Layer

> **Early development** — incomplete, unstable, and not ready for daily use.

Native Go + Gio controller for the Dark Project **ALU87A Onionite WL** (`342D:E410`). Goal: match [Web Lab](https://software.darkproject.eu/) for lighting, key remap, macros, Snap Tap, profiles, and TFT.

## Build

Go 1.22+ and a CGO toolchain (GCC / MinGW on Windows):

```bash
set CGO_ENABLED=1
go build -o layer.exe ./cmd/layer
```

## Run

```bash
./layer.exe              # UI
./layer.exe list
./layer.exe lighting -mode solid -color FF3C28 -bri 100
./layer.exe off
./layer.exe help
```

Close Web Lab before connecting — only one app can hold the HID interface.

## Status

| Area | Notes |
|------|--------|
| Lighting | GSKY feature-report path; still being validated on hardware |
| Keys / FN | Matrix write sessions |
| Macros / Snap Tap | Encoded and uploaded; lightly tested |
| Profiles | Hardware profile switch (1–3) |
| TFT | Speculative upload; not confirmed |
| Dongle (`E411`) | Not supported yet |

USB wired only for now.
