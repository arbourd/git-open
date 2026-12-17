function __fish_git_open_target
    set -l words (commandline -opc)
    set -l pending
    for word in $words[2..]
        if set -q pending[1]
            contains -- $pending -r --ref -R --remote; or return 1
            set -e pending
        else
            switch "$word"
                case --
                    set pending file
                case --path --commit --pr --mr --issue -r --ref -R --remote
                    set pending $word
                case '--path=*' '--commit=*' '--pr=*' '--mr=*' '--issue=*'
                    return 1
                case '-*'
                case '*'
                    return 1
            end
        end
    end
    if set -q pending[1]
        test "$pending" = "$argv[1]"
    else
        return 0
    end
end

complete -c git-open -f
complete -c git-open -n '__fish_git_open_target file' -F
complete -c git-open -n '__fish_git_open_target --path' -l path -r -F -d 'Open a file or folder'
complete -c git-open -n '__fish_git_open_target --commit' -l commit -x -d 'Open a commit by hash'
complete -c git-open -n '__fish_git_open_target --pr' -l pr -x -d 'Open a pull request'
complete -c git-open -n '__fish_git_open_target --mr' -l mr -x -d 'Open a pull request'
complete -c git-open -n '__fish_git_open_target --issue' -l issue -x -d 'Open an issue'
complete -c git-open -o r -l ref -x -a '(git for-each-ref --format="%(refname)" refs/heads refs/tags 2>/dev/null | string replace -r "^refs/[^/]*/" "" | path sort -u)' -d 'Select a branch, tag, or commit'
complete -c git-open -o R -l remote -x -a '(git remote 2>/dev/null)' -d 'Select a remote'
complete -c git-open -o n -l no-browser -d 'Print the URL'
complete -c git-open -o h -l help -d 'Show help'
complete -c git-open -o v -l version -d 'Show version'
