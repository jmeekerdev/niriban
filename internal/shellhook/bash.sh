# niriban shell hooks (bash). Install: eval "$(niriban shell-init bash)"
[[ $- == *i* ]] || return 0
[[ -n ${__niriban_loaded-} ]] && return 0
__niriban_loaded=1
__niriban_bin=${NIRIBAN_BIN:-niriban}
__niriban_hist=

# Prints the current history number and command as "NUM CMD".
__niriban_last() {
    local h
    h=$(HISTTIMEFORMAT='' builtin history 1)
    h=${h#"${h%%[![:space:]]*}"}
    printf '%s' "$h"
}

# Runs from PS0 (in a subshell) just before a command executes.
__niriban_preexec() {
    local h num
    h=$(__niriban_last)
    num=${h%%[[:space:]]*}
    [[ -n $num && $num != "$__niriban_hist" ]] || return 0
    h=${h#"$num"}
    "$__niriban_bin" emit shell start --shell bash --pid "$$" --cmd "${h#"${h%%[![:space:]]*}"}" >/dev/null 2>&1
}

# Runs from PROMPT_COMMAND; keeps $? intact for anything after it.
__niriban_precmd() {
    local s=$? h num
    h=$(__niriban_last)
    num=${h%%[[:space:]]*}
    if [[ -n $__niriban_hist && -n $num && $num != "$__niriban_hist" ]]; then
        "$__niriban_bin" emit shell end --shell bash --pid "$$" --status "$s" >/dev/null 2>&1
    fi
    __niriban_hist=$num
    return "$s"
}

PS0="${PS0-}"'$(__niriban_preexec)'
PROMPT_COMMAND="__niriban_precmd${PROMPT_COMMAND:+;$PROMPT_COMMAND}"
