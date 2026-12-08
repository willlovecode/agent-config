# Lean interactive Git Bash (trial). Started as `bash.exe --rcfile <this> -i`: no login
# shell, so /etc/profile and its profile.d scripts (~300 ms) are skipped. bin/bash.exe
# already sets MSYSTEM, TERM and PATH, and /etc/bash.bashrc (read before this file)
# loads ~/.config/git/git-prompt.sh. This file sets what /etc/profile would.
export LANG=${LANG:-en_US.UTF-8}            # profile.d/lang.sh spawns `locale` for this
export HOSTNAME=${HOSTNAME:-$COMPUTERNAME} SHELL=/usr/bin/bash USER=${USER:-$USERNAME}
export TMP=${TMP//\\//} TEMP=${TEMP//\\//}  # what /etc/profile does with cygpath -m
export TMPDIR=${TMPDIR:-$TMP}

alias ls='ls -F --color=auto --show-control-chars' ll='ls -l'
HISTSIZE=10000 HISTFILESIZE=20000 HISTCONTROL=ignoreboth
shopt -s histappend checkwinsize

# Tab completion: the first Tab completes as far as all matches agree and lists them,
# every further Tab steps through them in the line, Shift+Tab steps back.
# (/etc/inputrc already makes it case-insensitive.)
bind 'set show-all-if-ambiguous on' 2>/dev/null
bind 'set menu-complete-display-prefix on' 2>/dev/null
bind 'set colored-stats on' 2>/dev/null
bind 'set colored-completion-prefix on' 2>/dev/null
bind '"\e[Z": menu-complete-backward' 2>/dev/null   # Tab itself is bound below
bind 'set completion-query-items 200' 2>/dev/null   # ask "Display all N?" only above 200
bind 'set page-completions off' 2>/dev/null         # and no --More-- pager
bind 'set bell-style none' 2>/dev/null              # /etc/inputrc flashes the screen

# On Windows every file counts as executable, so command names would also complete to
# the DLLs, language files and drivers in System32 (~60 of 90 matches for `co`).
EXECIGNORE='*.[dD][lL][lL]:*.[mM][uU][iI]:*.[sS][yY][sS]:*.[nN][lL][sS]:*.[dD][rR][vV]:*.[oO][cC][xX]:*.[aA][xX]:*.[tT][lL][bB]:*.[cC][pP][lL]:*.[dD][aA][tT]'

# fzf: Ctrl+R searches the history, Ctrl+T inserts files, Alt+C changes directory,
# `**<Tab>` completes fuzzily (e.g. `cd **<Tab>`). `fzf --bash` is cached in two parts:
# the key bindings load now (3 ms), the completion part (~150 ms) on the first Tab.
fzf=~/AppData/Local/Microsoft/WinGet/Packages/junegunn.fzf_Microsoft.Winget.Source_8wekyb3d8bbwe/fzf.exe
[ -x "$fzf" ] || fzf=$(command -v fzf)   # a PATH search costs ~15 ms, so only as fallback
if [ -x "$fzf" ]; then
  if ! [ ~/.cache/fzf/keys.bash -nt "$fzf" ]; then
    mkdir -p ~/.cache/fzf
    "$fzf" --bash | sed '/^### end: key-bindings.bash ###$/q' >~/.cache/fzf/keys.bash
    "$fzf" --bash | sed -n '/^### completion.bash ###$/,$p' >~/.cache/fzf/completion.bash
  fi
  . ~/.cache/fzf/keys.bash
fi
unset fzf

# Until the first Tab, Tab is a macro: a hidden key that loads the completions (git's,
# then fzf's, which wraps the ones that exist when it loads), then menu-complete.
# Loading binds Tab straight to menu-complete, so the next Tabs step through the matches.
_load_completions() {
  [ -n "${_completions_loaded-}" ] && return
  _completions_loaded=1
  local m=${MSYSTEM:-MINGW64}  # MINGW64, or UCRT64 in newer Git for Windows
  . "/${m,,}/share/git/completion/git-completion.bash"
  [ -f ~/.cache/fzf/completion.bash ] && . ~/.cache/fzf/completion.bash
  bind '"\C-i": menu-complete'
}
bind -x '"\C-x\C-l": _load_completions' 2>/dev/null
bind '"\C-x\C-i": menu-complete' 2>/dev/null
bind '"\C-i": "\C-x\C-l\C-x\C-i"' 2>/dev/null

[ -f ~/.bashrc ] && . ~/.bashrc
