# Git for Windows sources this file instead of its own prompt setup
# (/etc/profile.d/git-prompt.sh checks for it), in login and non-login shells.
# Its own setup costs ~90 ms per start and `__git_ps1` ~110 ms per prompt.

# git completion loads on the first <Tab> after `git`; returning 124 makes
# bash retry with the completion the file has just registered.
_lazy_git_completion() {
  local m=${MSYSTEM:-MINGW64}  # MINGW64, or UCRT64 in newer Git for Windows
  . "/${m,,}/share/git/completion/git-completion.bash"
  return 124
}
complete -o bashdefault -o default -o nospace -F _lazy_git_completion git

# starship, with its init script cached and patched so that a prompt costs one
# process start instead of three: `starship time` becomes $EPOCHREALTIME, the
# job count (not shown) and the continuation prompt need no process at all.
_starship=~/AppData/Local/Microsoft/WinGet/Packages/Starship.Starship_Microsoft.Winget.Source_8wekyb3d8bbwe/starship.exe
[ -x "$_starship" ] || _starship=$(command -v starship)   # a PATH search costs ~15 ms
if [ -x "$_starship" ]; then
  # starship/bash.toml sits one folder up from this file's folder: ~/.config here,
  # ~/.agtk/terminal where agtk installed it.
  export STARSHIP_CONFIG=${BASH_SOURCE[0]%/*/*}/starship/bash.toml
  _init=~/.cache/starship/init.bash
  if ! [ "$_init" -nt "$_starship" ] || ! [ "$_init" -nt "${BASH_SOURCE[0]}" ]; then
    mkdir -p ~/.cache/starship
    "$_starship" init bash --print-full-init | sed \
      -e 's|"$(starship_preexec_ps0)"|${EPOCHREALTIME/./}/1000|' \
      -e 's|\$([^()]*starship\.exe time)|$(( ${EPOCHREALTIME/./} / 1000 ))|' \
      -e 's|for job in \$(jobs -p);.*|:|' \
      -e 's|^PS2=.*|PS2="\\[\\e[90m\\]∙\\[\\e[0m\\] "|' >"$_init"
  fi
  . "$_init"
else
  PS1='\n\[\e[33m\]\w\[\e[0m\]\n$ '
fi
unset _starship _init
