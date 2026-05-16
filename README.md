# Akko

A dark colorscheme derived from a photograph of pink tabebuia blossoms
against a steel sky in Akko, Israel. Shot on Fujifilm X100VI.

## Palette

Hue anchors extracted from the photo:

| Role | Name | Hex | Hue | Used for |
|---|---|---|---|---|
| Background | `bg` | `#201216` | H=342 | Editor background |
| Accent | `blossom` 🌸 | `#d67481` | H=352 | Keywords, accent, UI |
| Function | `leaf` 🌿 | `#81bba2` | H=155 | Functions, methods |
| Type | `sky` ☁️ | `#7ca1c0` | H=207 | Types, links, info |
| String | `amber` 🍂 | `#d07038` | H=22 | Strings, constants |
| Number | `sienna` | `#d65f41` | H=12 | Numbers, booleans |
| Error | `err` | `#d22c42` | H=352 | Errors, diff deleted |
| Success | `leaf` | `#81bba2` | H=155 | Git added, success |
| Warning | `gold` | `#d1a760` | H=38 | Warnings |
| Foreground | `txt1` | `#d9c8ce` | — | Normal text |

Full Base16 palette in [`akko.yaml`](./akko.yaml).

## Ports

| Application | File | Notes |
|---|---|---|
| **Neovim** | [DanyPops/nvim — lua/lush_theme/akko.lua](https://github.com/DanyPops/nvim/blob/main/lua/lush_theme/akko.lua) | Built with [lush.nvim](https://github.com/rktjmp/lush.nvim). Full treesitter, LSP, diagnostics coverage. |
| **Alacritty** | [`generated/alacritty-colors.toml`](./generated/alacritty-colors.toml) | Paste into `~/.config/alacritty/alacritty.toml` |
| **tmux** | [`generated/tmux-colors.conf`](./generated/tmux-colors.conf) | `source-file` from `.tmux.conf` |
| **KDE Plasma** | [`generated/kde.colors`](./generated/kde.colors) | Install to `~/.local/share/color-schemes/` then `plasma-apply-colorscheme Akko` |

## Installation

### Neovim (via lush.nvim)

```lua
-- lazy.nvim
{ "DanyPops/nvim", name = "akko" }
-- then: vim.cmd.colorscheme "akko"
```

### Alacritty

```toml
# alacritty.toml
[general]
import = ["~/path/to/akko/generated/alacritty-colors.toml"]
```

### tmux

```bash
# .tmux.conf
source-file ~/path/to/akko/generated/tmux-colors.conf
```

### KDE Plasma

```bash
cp generated/kde.colors ~/.local/share/color-schemes/Akko.colors
plasma-apply-colorscheme Akko
```

## Base16 spec

`akko.yaml` follows the [Base16 spec (v0.11)](https://github.com/tinted-theming/home).
Use any [Base16 builder](https://github.com/tinted-theming/tinted-builder-rust)
or [Tinty](https://github.com/tinted-theming/tinty) to generate configs for
[70+ supported applications](https://github.com/tinted-theming/home#supported-applications).

```bash
# Generate all supported app configs
tinty apply akko
```

> **Note on semantic divergence from Base16:**
> Standard Base16 assigns green (`base0B`) to strings and blue (`base0D`) to
> functions. Akko uses green (leaf) for functions and orange (amber) for strings
> — a triadic hue distribution. The Neovim Lush theme is the authoritative
> syntax mapping. Other app configs follow Base16 slot positions, which may
> differ slightly in semantic role.

## Source photo

`akko_bllom.JPG` — Pink tabebuia blossoms, Akko, March 2025  
Fujifilm X100VI · f/4 · 1/500s · ISO 160
