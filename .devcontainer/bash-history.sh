HISTFILE="$HOME/.bash-history/history"
shopt -s histappend
PROMPT_COMMAND+=( 'history -a' )
