package app

import "fmt"

// completionScript は指定した shell 向けの補完スクリプトを返す。
// paracell は cobra を使わない手書き CLI のため、補完スクリプトも
// 自前で持つ。サブコマンド・フラグは静的に、cell 名だけ `paracell ls`
// を呼んで動的に補完する。
func completionScript(shell string) (string, error) {
	switch shell {
	case "bash":
		return bashCompletion, nil
	case "zsh":
		return zshCompletion, nil
	case "fish":
		return fishCompletion, nil
	default:
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
}

const bashCompletion = `# bash completion for paracell
_paracell() {
    local cur cmd commands
    cur="${COMP_WORDS[COMP_CWORD]}"
    commands="init fork ls view clean pending ready version completion help"

    if [ "${COMP_CWORD}" -eq 1 ]; then
        COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
        return
    fi

    cmd="${COMP_WORDS[1]}"
    case "${cmd}" in
        clean)
            if [ "${COMP_CWORD}" -eq 2 ]; then
                local cells
                cells="$(paracell ls 2>/dev/null | tail -n +2 | cut -f1)"
                COMPREPLY=( $(compgen -W "${cells} --force" -- "${cur}") )
            else
                COMPREPLY=( $(compgen -W "--force" -- "${cur}") )
            fi
            ;;
        fork)
            COMPREPLY=( $(compgen -W "--template" -- "${cur}") )
            ;;
        completion)
            COMPREPLY=( $(compgen -W "bash zsh fish" -- "${cur}") )
            ;;
    esac
}
complete -F _paracell paracell
`

const zshCompletion = `#compdef paracell
_paracell() {
    local -a commands
    commands=(
        'init:initialize paracell.yaml'
        'fork:create a cell for an issue'
        'ls:list cells'
        'view:open the TUI'
        'clean:remove a cell'
        'pending:mark the current cell pending'
        'ready:mark the current cell ready'
        'version:print version'
        'completion:print shell completion script'
        'help:print usage'
    )

    _arguments -C \
        '1: :->command' \
        '*:: :->args'

    case $state in
        command)
            _describe -t commands 'paracell command' commands
            ;;
        args)
            case $words[1] in
                clean)
                    local -a cells
                    cells=(${(f)"$(paracell ls 2>/dev/null | tail -n +2 | cut -f1)"})
                    _describe -t cells 'cell' cells
                    _values 'flag' '--force'
                    ;;
                fork)
                    _values 'flag' '--template'
                    ;;
                completion)
                    _values 'shell' 'bash' 'zsh' 'fish'
                    ;;
            esac
            ;;
    esac
}
compdef _paracell paracell
`

const fishCompletion = `# fish completion for paracell
function __paracell_cells
    paracell ls 2>/dev/null | tail -n +2 | cut -f1
end

complete -c paracell -f
complete -c paracell -n '__fish_use_subcommand' -a init -d 'initialize paracell.yaml'
complete -c paracell -n '__fish_use_subcommand' -a fork -d 'create a cell for an issue'
complete -c paracell -n '__fish_use_subcommand' -a ls -d 'list cells'
complete -c paracell -n '__fish_use_subcommand' -a view -d 'open the TUI'
complete -c paracell -n '__fish_use_subcommand' -a clean -d 'remove a cell'
complete -c paracell -n '__fish_use_subcommand' -a pending -d 'mark the current cell pending'
complete -c paracell -n '__fish_use_subcommand' -a ready -d 'mark the current cell ready'
complete -c paracell -n '__fish_use_subcommand' -a version -d 'print version'
complete -c paracell -n '__fish_use_subcommand' -a completion -d 'print shell completion script'
complete -c paracell -n '__fish_use_subcommand' -a help -d 'print usage'

complete -c paracell -n '__fish_seen_subcommand_from clean' -a '(__paracell_cells)'
complete -c paracell -n '__fish_seen_subcommand_from clean' -l force
complete -c paracell -n '__fish_seen_subcommand_from fork' -l template
complete -c paracell -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'
`
