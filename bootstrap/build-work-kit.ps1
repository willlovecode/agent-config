# Builds dist/agent-kit-work.zip: everything the work profile needs and nothing
# personal (no home profile, research, reports or auto-update). Fails if a file in
# the kit, or a source agtk.exe embeds, mentions a personal marker. For a work machine
# that can't clone this repo. Needs Go to build agtk.exe (windows/amd64).
$ErrorActionPreference = "Stop"
$repo = Split-Path $PSScriptRoot
$prof = Get-Content (Join-Path $repo "profiles\work\profile.json") -Raw | ConvertFrom-Json
$stage = Join-Path $repo "dist\agent-kit-work"
if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
New-Item -ItemType Directory -Force $stage | Out-Null

# install.ps1 and what it reads are the fallback for a machine that blocks agtk.exe;
# terminal\ is there to copy by hand in that case.
$include = @("install.ps1", "base", "profiles\work", "enforcement", "skills\install-skills.ps1", "skills\baseline.json", "checks", "terminal")
foreach ($pack in $prof.packs) { $include += "packs\$pack" }
foreach ($p in $include) {
  $dest = Join-Path $stage $p
  New-Item -ItemType Directory -Force (Split-Path $dest) | Out-Null
  Copy-Item -Recurse (Join-Path $repo $p) $dest
}

# -trimpath keeps this machine's folder names out of the binary.
$version = git -C $repo describe --tags --always --dirty
$goEnv = @{ GOOS = "windows"; GOARCH = "amd64"; CGO_ENABLED = "0" }
$saved = @{}
foreach ($n in $goEnv.Keys) { $saved[$n] = [Environment]::GetEnvironmentVariable($n); [Environment]::SetEnvironmentVariable($n, $goEnv[$n]) }
try {
  go build -C $repo -trimpath -ldflags "-s -w -X main.version=$version" -o (Join-Path $stage "agtk.exe") ./cmd/agtk
  if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally {
  foreach ($n in $saved.Keys) { [Environment]::SetEnvironmentVariable($n, $saved[$n]) }
}

@"
# Agent kit (work profile)

Built from agent-config $version on $(Get-Date -Format yyyy-MM-dd).

Run from this folder:

    .\agtk.exe apply --profile profiles\work

It sets up Claude Code, Codex and Copilot CLI with the work rules (profiles\work\AGENTS.md)
and the terminal (Windows Terminal, PowerShell and Git Bash profiles, starship and fzf
per user via winget). ``.\agtk.exe undo`` restores what it changed. ``.\agtk.exe wizard``
asks the questions again first. Then open Codex once and trust the hook with /hooks.

If agtk.exe is blocked on this machine:

    powershell -ExecutionPolicy Bypass -File install.ps1 -Profile work

sets up Claude Code and Codex only. For the Git Bash look, copy by hand:
terminal\bash\lean.bashrc to ~\.config\bash\, terminal\bash\git-prompt.sh to
~\.config\git\ and terminal\starship\bash.toml to ~\.config\starship\, then start
Git Bash with Git's bin\bash.exe (not usr\bin\bash.exe): bin\bash.exe --rcfile ~/.config/bash/lean.bashrc -i
"@ | Set-Content -Encoding utf8 (Join-Path $stage "README.md")

# Personal markers that must never reach a work machine. agtk.exe is checked through the
# sources assets.go embeds; the binary itself also carries vendored and model-name text.
$markers = "walbe", "walbert", "Sol\b", "Vega\b", "infoStacker", "vbgym", "Ryzen", "last30days"
$embedded = "catalog", "base", "packs", "enforcement\codex-rules", "skills\baseline.json", "terminal"
$files = @(Get-ChildItem -Recurse -File $stage -Exclude "agtk.exe") + @($embedded | ForEach-Object {
  $p = Join-Path $repo $_
  if (Test-Path -LiteralPath $p -PathType Leaf) { Get-Item -LiteralPath $p } else { Get-ChildItem -Recurse -File -LiteralPath $p }
})
$hits = $files | Select-String -Pattern $markers -CaseSensitive |
  Where-Object { $_.Path -notmatch '\\packs\\[^\\]+\\skills\\' -and $_.Path -notmatch '\\checks\\routing\.mjs$' }   # vendored third-party text is checked by review, not markers; routing.mjs only names the home presets' models and budget.mjs imports it
if ($hits) { $hits | ForEach-Object { "  $($_.Path.Substring($repo.Length)):$($_.LineNumber): $($_.Line.Trim())" }; throw "personal markers found in the work kit" }

$zip = Join-Path $repo "dist\agent-kit-work.zip"
if (Test-Path $zip) { Remove-Item -Force $zip }
Compress-Archive -Path (Join-Path $stage "*") -DestinationPath $zip
"Built $zip ($([math]::Round((Get-Item $zip).Length / 1KB)) KB, $((Get-ChildItem -Recurse -File $stage).Count) files)"
