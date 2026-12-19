#compdef git-open

_git_open_files() {
    _files -W "$git_open_directory"
}

_git_open_refs() {
    local -a refs
    refs=("${(@f)$(git -C "$git_open_directory" for-each-ref --format='%(refname)' refs/heads refs/tags 2>/dev/null | sed 's|^refs/[^/]*/||' | sort -u)}")
    compadd -a refs
}

_git_open_remotes() {
    local -a remotes
    remotes=("${(@f)$(git -C "$git_open_directory" remote 2>/dev/null)}")
    compadd -a remotes
}

_git_open() {
    emulate -L zsh
    eval "$_comp_setup"
    local -a words=( "${words[@]}" )
    local CURRENT=$CURRENT
    if [[ $words[1] == open ]] && (( ${+opt_args[-c]} || ${+opt_args[--config-env]} ||
          ${+opt_args[--git-dir]} || ${+opt_args[--work-tree]} ||
          ${+opt_args[--namespace]} || ${+opt_args[--bare]} )); then
        _ret=0
        return 0
    fi
    if [[ -n ${__git_cmd_idx-} ]]; then
        local i
        for ((i = 2; i <= __git_cmd_idx; i++)); do
            case "$words[i]" in
                -C) ((i++)) ;;
                -c*|--config-env*|--git-dir*|--work-tree*|--namespace*|--bare)
                    _ret=0
                    return 0 ;;
            esac
        done
    fi
    local git_open_directory=$PWD directory
    local -a git_directories
    if (( ${#__git_C_args[@]} )); then
        git_directories=( "${(@)__git_C_args}" )
    elif [[ -n ${opt_args[-C]-} ]]; then
        git_directories=( -C "${(Q)opt_args[-C]}" )
    fi
    local i
    for ((i = 2; i <= ${#git_directories}; i += 2)); do
        directory=$git_directories[i]
        case "$directory" in
            '') ;;
            /*) git_open_directory=$directory ;;
            *) git_open_directory+=/"$directory" ;;
        esac
    done
    if [[ -n ${__git_cmd_idx-} ]]; then
        words=( "${words[@]:$__git_cmd_idx}" )
        CURRENT=$((cword - __git_cmd_idx + 1))
    fi
    _arguments -S \
        '(-h --help)'{-h,--help}'[Show help]' \
        '(-v --version)'{-v,--version}'[Show version]' \
        '(-n --no-browser)'{-n,--no-browser}'[Print the URL]' \
        '(-r --ref)'{-r,--ref=}'[Select a branch, tag, or commit]:ref:_git_open_refs' \
        '(-R --remote)'{-R,--remote=}'[Select a remote]:remote:_git_open_remotes' \
        '(1 --commit --pr --mr --issue)--path=[Open a file or folder]:path:_git_open_files' \
        '(1 --path --pr --mr --issue)--commit=[Open a commit by hash]:commit:' \
        '(1 --path --commit --pr --mr --issue)'{--pr=,--mr=}'[Open a pull request]:number:' \
        '(1 --path --commit --pr --mr)--issue=[Open an issue]:number:' \
        '(--path --commit --pr --mr --issue)1:target:_git_open_files'
    local result=$?
    if (( result == 0 )) && [[ -n ${__git_cmd_idx-} ]]; then
        _ret=0
    fi
    return $result
}

_git-open() { _git_open "$@"; }

if (( ${+compstate} )); then
    _git_open "$@"
elif (( ${+functions[compdef]} )); then
    compdef _git_open git-open
fi
