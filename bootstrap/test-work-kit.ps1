# Unpacks dist/agent-kit-work.zip and installs the work profile from it with the kit's
# own agtk.exe into a scratch home, then undoes it. Catches a kit that misses something
# agtk or the fallback needs. CI runs it after build-work-kit.ps1. Leaves the scratch
# folder in %TEMP% for inspection.
$ErrorActionPreference = "Stop"
$repo = Split-Path $PSScriptRoot
$zip = Join-Path $repo "dist\agent-kit-work.zip"
$scratch = Join-Path ([IO.Path]::GetTempPath()) ("agent-kit-test-" + [guid]::NewGuid().ToString("N").Substring(0, 8))
$kit = Join-Path $scratch "kit"
$fake = Join-Path $scratch "home"
Expand-Archive $zip $kit

foreach ($p in "agtk.exe", "profiles\work\profile.yaml", "terminal\tools.json", "install.ps1") {
  if (-not (Test-Path (Join-Path $kit $p))) { throw "work kit lacks $p" }
}

# Everything agtk writes goes below the scratch home, Windows Terminal settings included.
# The real values come back afterwards, also after a failure, so a console that ran this
# script still points at the real home.
$saved = @{}
foreach ($n in "USERPROFILE", "HOME", "LOCALAPPDATA", "APPDATA") { $saved[$n] = [Environment]::GetEnvironmentVariable($n) }
try {
  $env:USERPROFILE = $fake
  $env:HOME = $fake
  $env:LOCALAPPDATA = Join-Path $fake "AppData\Local"
  $env:APPDATA = Join-Path $fake "AppData\Roaming"
  New-Item -ItemType Directory -Force $env:LOCALAPPDATA, $env:APPDATA | Out-Null

  & (Join-Path $kit "agtk.exe") apply --profile (Join-Path $kit "profiles\work") --tier A --skip-tools
  if ($LASTEXITCODE -ne 0) { throw "agtk apply from the work kit failed" }
  foreach ($p in ".codex\AGENTS.md", ".copilot\instructions\agtk.instructions.md", ".agtk\terminal\bash\lean.bashrc") {
    if (-not (Test-Path (Join-Path $fake $p))) { throw "apply from the work kit did not write $p" }
  }
  & (Join-Path $kit "agtk.exe") undo
  if ($LASTEXITCODE -ne 0) { throw "agtk undo failed" }
  if (Test-Path (Join-Path $fake ".codex\AGENTS.md")) { throw "undo left agent instructions in $fake" }
} finally {
  foreach ($n in $saved.Keys) { [Environment]::SetEnvironmentVariable($n, $saved[$n]) }
}
"Work kit applies and undoes cleanly (scratch: $scratch)"
