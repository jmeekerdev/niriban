# niriban shell hooks (bash). Install: eval "$(niriban shell-init bash)"
[[ $- == *i* ]] || return 0
[[ -n ${__niriban_loaded-} ]] && return 0
__niriban_loaded=1
__niriban_bin=${NIRIBAN_BIN:-niriban}
__niriban_ran=
__niriban_hide=

# The hook enforces ignorespace itself: bash's would make a hidden command look like a repeat.
if [[ :$HISTCONTROL: == *:ignoreboth:* ]]; then
    HISTCONTROL=${HISTCONTROL//ignoreboth/ignoredups} __niriban_hide=1
elif [[ :$HISTCONTROL: == *:ignorespace:* ]]; then
    HISTCONTROL=${HISTCONTROL//ignorespace/} __niriban_hide=1
fi

# Prints the last history entry as "NUM CMD"; a repeat under ignoredups shows the same entry again.
__niriban_last() {
    local h
    h=$(HISTTIMEFORMAT='' builtin history 1)
    printf '%s' "${h#"${h%%[![:space:]]*}"}"
}

# Prints the command of a "NUM CMD" entry; keeps a leading space only when that hides it.
__niriban_cmd() {
    local h=${1#*[[:digit:]] }
    h=${h# }
    [[ -n $__niriban_hide ]] || h=${h#"${h%%[![:space:]]*}"}
    printf '%s' "$h"
}

# Runs from PS0 (in a subshell) just before a command executes.
__niriban_preexec() {
    local c
    c=$(__niriban_cmd "$(__niriban_last)")
    [[ -n $c && $c != [[:space:]]* ]] || return 0
    "$__niriban_bin" emit shell start --shell bash --pid "$$" --cmd "$c" >/dev/null 2>&1
}

# Runs from PROMPT_COMMAND; keeps $? intact for anything after it.
__niriban_precmd() {
    local s=$? h c
    if [[ -n $__niriban_ran ]]; then
        h=$(__niriban_last)
        c=$(__niriban_cmd "$h")
        if [[ $c == [[:space:]]* ]]; then
            builtin history -d "${h%%[[:space:]]*}"
        elif [[ -n $c ]]; then # matches preexec, which emitted a start
            "$__niriban_bin" emit shell end --shell bash --pid "$$" --status "$s" >/dev/null 2>&1
        fi
    fi
    __niriban_ran=
    return "$s"
}

# The array subscript sets __niriban_ran in this shell, only when a command actually runs.
PS0="${PS0-}"'${__niriban_ps0[__niriban_ran=1]}$(__niriban_preexec)'
PROMPT_COMMAND="__niriban_precmd${PROMPT_COMMAND:+;$PROMPT_COMMAND}"
