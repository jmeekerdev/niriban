# niriban shell hooks (fish). Install: niriban shell-init fish | source
status is-interactive; or exit 0
set -q __niriban_loaded; and exit 0
set -g __niriban_loaded 1
set -q NIRIBAN_BIN; and set -g __niriban_bin $NIRIBAN_BIN; or set -g __niriban_bin niriban

function __niriban_preexec --on-event fish_preexec
    string match -q -- ' *' $argv[1]; and return
    set -g __niriban_running 1
    $__niriban_bin emit shell start --shell fish --pid $fish_pid --cmd "$argv[1]" >/dev/null 2>&1
end

function __niriban_postexec --on-event fish_postexec
    set -l s $status
    set -q __niriban_running; or return
    set -e __niriban_running
    $__niriban_bin emit shell end --shell fish --pid $fish_pid --status $s >/dev/null 2>&1
end
