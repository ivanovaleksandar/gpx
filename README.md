# gpx

Interactive Google project switcher with fzf integration.

## Installation

```bash
go install github.com/ivanovaleksandar/gpx@latest
```

## Setup

### Linux & macOS

Add to `~/.bashrc` or `~/.zshrc`:

```bash
gpx() {
    eval $(command gpx "$@")
}
```

Or for Fish shell, add to `~/.config/fish/config.fish`:

```fish
function gpx
    eval (command gpx $argv)
end
```

### Windows (PowerShell)

Add to your PowerShell profile:

```powershell
function gpx {
    Invoke-Expression (& gpx.exe $args)
}
```

## Usage

```bash
gpx
```

Selects a project with fzf (if installed) and sets `GOOGLE_CLOUD_PROJECT` and `CLOUDSDK_CORE_PROJECT` environment variables.

## Requirements

- Gcloud CLI (`gcloud`)
- fzf (optional, falls back to list mode)
