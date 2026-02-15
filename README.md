# 🐍 Snake Deluxe

A modern, feature-rich Snake game for the terminal — built with Go, Cobra, and Bubble Tea.

snake-deluxe takes the classic Snake experience and upgrades it with powerups, local multiplayer, presets, and a
polished TUI interface.

Built by [Neil Mahajan](https://links.neilsmahajan.com/)  
MIT Licensed

---

## ✨ Features

- 🎮 Interactive TUI main menu
- 🧑🤝🧑 Local multiplayer (2 players)
- ⚡ Powerups system
- 📏 Customizable board sizes
- 🚀 Adjustable speed / difficulty presets
- 🎨 Styled with Lip Gloss
- 🧠 Clean architecture (separated game engine)
- 🛠 CLI flags for power users
- ✅ Fully written in Go

---

## 🧱 Tech Stack

- **Go**
- **Cobra** — CLI framework
- **Bubble Tea** — TUI framework
- **Lip Gloss** — styling
- (Optional) Gin — future multiplayer server mode

---

## 🚀 Installation

### Install via Go

```bash
go install github.com/neilsmahajan/snake-deluxe@latest
```

Make sure your `$GOPATH/bin` (or `$HOME/go/bin`) is in your `PATH`.

### Clone & Run

```bash
git clone https://github.com/neilsmahajan/snake-deluxe.git
cd snake-deluxe
go run main.go
```

---

## 🎮 Usage

### Launch Interactive Menu

```bash
snake-deluxe
```

This opens the main TUI menu where you can configure:

- Single player or local multiplayer
- Board size
- Speed / difficulty
- Powerups on/off
- Presets

---

### Quick Start with Defaults

```bash
snake-deluxe play
```

---

### Power User Mode (CLI Flags)

You can bypass the setup screen with flags:

```bash
snake-deluxe play \
  --width 40 \
  --height 20 \
  --speed 120 \
  --multiplayer \
  --powerups
```

#### Available Flags

| Flag            | Description                      |
|-----------------|----------------------------------|
| `--quick`       | Enable quick start with defaults |
| `--width`       | Board width                      |
| `--height`      | Board height                     |
| `--speed`       | Tick speed in milliseconds       |
| `--multiplayer` | Enable local multiplayer         |
| `--powerups`    | Enable powerups                  |

Run:

```bash
snake-deluxe play --help
```

for full options.

---

## 🕹 Controls

### Player 1

- Arrow keys

### Player 2 (Multiplayer)

- `W` — Up
- `A` — Left
- `S` — Down
- `D` — Right

### Global

- `q` — Quit
- `esc` — Back
- `ctrl+c` — Exit

---

## ⚡ Powerups

Powerups add chaotic fun to the classic experience. Examples include:

- Speed boost
- Slow opponents
- Ghost mode

Powerups can be enabled or disabled in setup.

---

## 🏗 Architecture

snake-deluxe is structured with clean separation of concerns:

```
cmd/            → Cobra CLI commands
internal/game/  → Pure game engine logic
internal/tui/   → Bubble Tea UI layer
internal/app/   → Application wiring
```

The core game engine is fully UI-agnostic, making it:

- ✅ Easily testable
- ✅ Extendable
- ✅ Ready for networking
- ✅ Replay-compatible

---

## 🎯 Design Goals

- Keep game logic independent of rendering
- Provide both casual and power-user UX
- Make multiplayer simple but extensible
- Keep codebase clean and idiomatic Go
- Make it fun

---

## 🛣 Roadmap

- Online multiplayer
- AI bot opponents
- Replay system
- High score persistence
- Theming system
- Preset game modes
- Dedicated server mode

---

## 🤝 Contributing

PRs and suggestions are welcome.

If you’d like to contribute:

1. Fork the repository
2. Create a feature branch
3. Open a PR

---

## 📜 License

MIT License

Copyright (c) 2026 Neil Mahajan

---

## 👋 About the Author

**Neil Mahajan**  
Software Engineer

Links:  
https://links.neilsmahajan.com/

---

Enjoy the game 🐍
