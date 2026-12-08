function sudo {
  param(
    [Parameter(Mandatory=$true, ValueFromRemainingArguments)]
    [string[]] $Command
  )
  # Re-launch PowerShell elevated, passing the original command
  Start-Process -FilePath pwsh -Verb runAs -ArgumentList (
    '-NoProfile','-Command', $Command -join ' '
  )
}
