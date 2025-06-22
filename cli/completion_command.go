package cli

import (
	"fmt"
	"sort"
	"strings"
)

func init() {
	register("completion", command{
		summary: "a script that completes commands and options as you type, for bash, zsh or fish",
		usage:   "springline completion bash|zsh|fish",
		run:     completionCommand,
	})
}

// options are the options a command takes, as they are typed.
func options(name string) []string {
	var out []string
	for _, f := range optionsOf(name) {
		out = append(out, "--"+f.Name)
	}
	return out
}

func commandNames() []string {
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func bashCompletion() string {
	var b strings.Builder
	names := commandNames()
	b.WriteString("# springline completion for bash: source this file, or put it in bash_completion.d\n")
	b.WriteString("_springline() {\n")
	b.WriteString("  local cur=\"${COMP_WORDS[COMP_CWORD]}\" opts=\"\"\n")
	b.WriteString("  if [ \"$COMP_CWORD\" -eq 1 ]; then\n")
	fmt.Fprintf(&b, "    COMPREPLY=($(compgen -W \"%s help version\" -- \"$cur\"))\n", strings.Join(names, " "))
	b.WriteString("    return\n  fi\n")
	b.WriteString("  case \"${COMP_WORDS[1]}\" in\n")
	for _, n := range names {
		fmt.Fprintf(&b, "    %s) opts=\"%s\" ;;\n", n, strings.Join(options(n), " "))
	}
	fmt.Fprintf(&b, "    help) COMPREPLY=($(compgen -W \"%s files\" -- \"$cur\")); return ;;\n", strings.Join(names, " "))
	b.WriteString("  esac\n")
	b.WriteString("  if [[ \"$cur\" == -* ]]; then\n")
	b.WriteString("    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n")
	b.WriteString("  else\n")
	b.WriteString("    COMPREPLY=($(compgen -f -X '!*.json' -- \"$cur\") $(compgen -d -- \"$cur\"))\n")
	b.WriteString("  fi\n}\n")
	b.WriteString("complete -F _springline springline\n")
	return b.String()
}

func fishCompletion() string {
	var b strings.Builder
	b.WriteString("# springline completion for fish: put this file in ~/.config/fish/completions\n")
	b.WriteString("complete -c springline -f\n")
	for _, n := range commandNames() {
		c := commands[n]
		fmt.Fprintf(&b, "complete -c springline -n __fish_use_subcommand -a %s -d %s\n", n, fishQuote(c.summary))
		for _, o := range options(n) {
			fmt.Fprintf(&b, "complete -c springline -n '__fish_seen_subcommand_from %s' -l %s\n", n, strings.TrimPrefix(o, "--"))
		}
		fmt.Fprintf(&b, "complete -c springline -n '__fish_seen_subcommand_from %s' -k -a '(__fish_complete_suffix .json)'\n", n)
	}
	return b.String()
}

// fishQuote quotes a description for fish, which takes a backslash or a quote inside
// single quotes only when escaped.
func fishQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func completionCommand(e env, args []string) error {
	fs := flags("completion")
	shell, err := parse(fs, args)
	if err != nil {
		return usagef("name the shell: bash, zsh or fish")
	}
	switch shell {
	case "bash":
		fmt.Fprint(e.stdout, bashCompletion())
	case "zsh":
		// zsh reads bash completions through its own bashcompinit
		fmt.Fprint(e.stdout, "# springline completion for zsh: source this file from .zshrc\n")
		fmt.Fprint(e.stdout, "autoload -U +X bashcompinit && bashcompinit\n")
		fmt.Fprint(e.stdout, bashCompletion())
	case "fish":
		fmt.Fprint(e.stdout, fishCompletion())
	default:
		return usagef("no completion for %q; give bash, zsh or fish", shell)
	}
	return nil
}
