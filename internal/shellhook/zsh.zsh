# niriban shell hooks (zsh). Install: eval "$(niriban shell-init zsh)"
[[ -o interactive ]] || return 0
(( ${+__niriban_loaded} )) && return 0
typeset -g __niriban_loaded=1
typeset -g __niriban_bin=${NIRIBAN_BIN:-niriban}
typeset -g __niriban_running=

__niriban_preexec() {
    [[ $1 == ' '* ]] && return 0
    __niriban_running=1
    "$__niriban_bin" emit shell start --shell zsh --pid "$$" --cmd "$1" >/dev/null 2>&1
}

__niriban_precmd() {
    local s=$?
    if [[ -n $__niriban_running ]]; then
        __niriban_running=
        "$__niriban_bin" emit shell end --shell zsh --pid "$$" --status "$s" >/dev/null 2>&1
    fi
    return $s
}

typeset -ga preexec_functions precmd_functions
preexec_functions+=(__niriban_preexec)
precmd_functions=(__niriban_precmd $precmd_functions)
