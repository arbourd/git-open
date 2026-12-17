if (( BASH_VERSINFO[0] < 4 )); then
    return
fi

# Decode shell quoting without expanding the word.
_git_open_unquote() {
    local word=$1 quote="" char i escape decoded
    REPLY=""
    REPLY_RETAINED=""
    for ((i = 0; i < ${#word}; i++)); do
        char=${word:i:1}
        if [[ $quote == ansi ]]; then
            if [[ $char == "'" ]]; then
                quote=""
            elif [[ $char == \\ && ${word:i+1} =~ ^(x[[:xdigit:]]{1,2}|u[[:xdigit:]]{1,4}|U[[:xdigit:]]{1,8}|[0-7]{1,3}|[abefnrtvE\\]) ]]; then
                escape=${BASH_REMATCH[1]}
                [[ $escape != [0-7]* ]] || escape=0$escape
                printf -v decoded '%b' "\\$escape"
                REPLY+=$decoded
                ((i += ${#BASH_REMATCH[1]}))
            elif [[ $char == \\ && ( ${word:i+1:1} == "'" || ${word:i+1:1} == '"' || ${word:i+1:1} == '?' ) ]]; then
                ((i++))
                REPLY+=${word:i:1}
            else
                REPLY+=$char
            fi
        elif [[ $quote == "'" ]]; then
            if [[ $char == "'" ]]; then quote=""; else REPLY+=$char; fi
        elif [[ $char == \\ ]]; then
            if (( i + 1 < ${#word} )); then
                ((i++))
                char=${word:i:1}
                if [[ $quote == '"' && $char != '$' && $char != '`' && $char != '"' && $char != '\' && $char != $'\n' ]]; then
                    REPLY+='\'
                fi
                REPLY+=$char
            fi
        elif [[ -n $quote ]]; then
            if [[ $char == "$quote" ]]; then quote=""; else REPLY+=$char; fi
        elif [[ $char == '$' && ${word:i+1:1} == "'" ]]; then
            REPLY_RETAINED=$REPLY
            quote=ansi
            ((i++))
        elif [[ $char == "'" || $char == '"' ]]; then
            REPLY_RETAINED=$REPLY
            quote=$char
        else
            REPLY+=$char
        fi
    done
    REPLY_QUOTE=$quote
}

_git_open() {
    local start=1 i arg previous="" positional=0 target=0
    local -a args=()
    local index
    if [[ -n ${__git_cmd_idx-} ]]; then
        args=("${words[@]}")
        index=$cword
        start=$((__git_cmd_idx + 1))
        COMPREPLY=()
        compopt +o default +o bashdefault +o nospace 2>/dev/null
        for ((i = 1; i < __git_cmd_idx; i++)); do
            case "${args[i]}" in
                -C) ((i++)) ;;
                -c*|--config-env*|--git-dir*|--work-tree*|--namespace*|--bare) return ;;
            esac
        done
    elif declare -F _get_comp_words_by_ref >/dev/null; then
        local words cword
        _get_comp_words_by_ref -n =: words cword
        args=("${words[@]}")
        index=$cword
    else
        # Rejoin punctuation tokens when bash-completion is absent.
        local word last previous_word separators adjacent
        local remaining=${COMP_LINE:0:COMP_POINT}
        separators=${COMP_WORDBREAKS//[^=:]/}
        for ((i = 0; i <= COMP_CWORD; i++)); do
            word=${COMP_WORDS[i]}
            adjacent=1
            if [[ $remaining == [[:space:]]* ]]; then
                adjacent=0
                remaining=${remaining#"${remaining%%[![:space:]]*}"}
            fi
            if [[ $remaining == "$word"* ]]; then
                remaining=${remaining#"$word"}
            else
                remaining=""
            fi
            last=$((${#args[@]} - 1))
            previous_word=""
            (( i > 0 )) && previous_word=${COMP_WORDS[i-1]}
            if (( last >= 1 && adjacent )) && [[ -n $separators ]] &&
                [[ ( -n $word && ${word//[^$separators]/} == "$word" ) ||
                   ( -n $previous_word && ${previous_word//[^$separators]/} == "$previous_word" ) ]]; then
                args[last]+=$word
            else
                args+=("$word")
            fi
        done
        index=$((${#args[@]} - 1))
    fi
    local prefix=${args[index]} candidate
    COMPREPLY=()

    for ((i = start; i < index; i++)); do
        arg=${args[i]}
        if [[ -n $previous ]]; then
            previous=""
            continue
        fi
        if (( positional )); then
            target=1
            continue
        fi

        case "$arg" in
            --) positional=1 ;;
            --path|--commit|--pr|--mr|--issue)
                target=1
                previous=$arg
                ;;
            --path=*|--commit=*|--pr=*|--mr=*|--issue=*) target=1 ;;
            -r|--ref|-R|--remote) previous=$arg ;;
            -*) ;;
            *) target=1 ;;
        esac
    done

    local file_prefix=$prefix option_prefix="" options replacement_prefix=""
    local value_kind=""
    case "$previous" in
        -r|--ref) value_kind=ref ;;
        -R|--remote) value_kind=remote ;;
        ""|--path) ;;
        *) return ;;
    esac
    if [[ -z $previous ]] && (( !positional )); then
        case "$prefix" in
            --ref=*) value_kind=ref; option_prefix=--ref=; file_prefix=${prefix#--ref=} ;;
            --remote=*) value_kind=remote; option_prefix=--remote=; file_prefix=${prefix#--remote=} ;;
        esac
    fi
    if [[ -z $value_kind ]]; then
        if [[ -z $previous ]] && (( !positional )) && [[ $prefix == --path=* ]]; then
            (( target )) && return
            file_prefix=${prefix#--path=}
            option_prefix=--path=
        elif [[ -z $previous && $prefix == -* ]] && (( !positional )); then
            options='-h --help -v --version -n --no-browser -r --ref -R --remote'
            (( target )) || options="$options --path --commit --pr --mr --issue"
            while IFS= read -r candidate; do
                COMPREPLY+=("$candidate")
            done < <(compgen -W "$options" -- "$prefix")
            return
        elif [[ -z $previous ]] && (( target )); then
            return
        fi
    fi

    # Readline replaces only the portion of the word after the last word break.
    local raw_word=${COMP_WORDS[COMP_CWORD]}
    if [[ $prefix != "$raw_word" && $prefix == *"$raw_word" ]]; then
        replacement_prefix=${prefix%"$raw_word"}
        if [[ -n $raw_word && ${raw_word//[^=:]/} == "$raw_word" ]]; then
            replacement_prefix=$prefix
        fi
    fi
    local REPLY REPLY_QUOTE REPLY_RETAINED
    _git_open_unquote "$replacement_prefix"
    replacement_prefix=$REPLY
    _git_open_unquote "$file_prefix"
    file_prefix=$REPLY
    if [[ -n $REPLY_QUOTE ]] && (( ${#option_prefix} + ${#REPLY_RETAINED} > ${#replacement_prefix} )); then
        replacement_prefix=$option_prefix$REPLY_RETAINED
    fi
    while IFS= read -r candidate; do
        [[ $candidate == "$file_prefix"* ]] || continue
        candidate=$option_prefix$candidate
        candidate=${candidate#"$replacement_prefix"}
        if [[ -n $value_kind ]]; then
            case "$REPLY_QUOTE" in
                ansi) candidate=${candidate//\\/\\\\}
                      candidate=${candidate//\'/\\\'} ;;
                "'") candidate=${candidate//\'/\'\\\'\'} ;;
                '"') candidate=${candidate//\\/\\\\}
                     candidate=${candidate//\$/\\\$}
                     candidate=${candidate//\`/\\\`}
                     candidate=${candidate//\"/\\\"} ;;
                *) printf -v candidate '%q' "$candidate" ;;
            esac
        fi
        COMPREPLY+=("$candidate")
    done < <(
        for ((i = 1; i < ${#__git_C_args[@]}; i += 2)); do
            [[ -z ${__git_C_args[i]} ]] || CDPATH= cd -- "${__git_C_args[i]}" || exit
        done
        if [[ $value_kind == ref ]]; then
            git for-each-ref --format='%(refname)' refs/heads refs/tags 2>/dev/null | sed 's|^refs/[^/]*/||' | sort -u
        elif [[ $value_kind == remote ]]; then
            git remote 2>/dev/null
        else
            while IFS= read -r candidate; do
                if [[ -d $candidate && $candidate != */ ]]; then candidate+=/; fi
                printf '%s\n' "$candidate"
            done < <(compgen -f -- "$file_prefix")
        fi
    )
    if [[ -z $value_kind ]]; then
        compopt -o filenames 2>/dev/null
        if [[ ${#COMPREPLY[@]} -eq 1 && ${COMPREPLY[0]} == */ ]]; then
            compopt -o nospace 2>/dev/null
        fi
    else
        compopt +o filenames 2>/dev/null
    fi
}
complete -F _git_open git-open
