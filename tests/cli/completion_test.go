package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestBashCompletion(t *testing.T) {
	r := run("completion", "bash")
	if r.code != cli.OK || !strings.HasSuffix(r.out, "complete -F _springline springline\n") {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{
		"    thrust) opts=\"--axle --csv --factor --json --safest --strength-factor --through\" ;;\n",
		"    completion) opts=\"\" ;;\n",
		" help version\"",
	} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	// every command is offered after springline
	first := r.out[strings.Index(r.out, "compgen -W \"")+len("compgen -W \""):]
	first = first[:strings.Index(first, "\"")]
	if n := len(strings.Fields(first)); n != len(strings.Fields(commandList(t)))+2 {
		t.Errorf("%d words offered: %s", n, first)
	}
	// and the script is good bash where there is a bash to ask
	// on Windows the bash found first may be the launcher for a Linux that is not there
	if runtime.GOOS == "windows" {
		t.Skip("bash on Windows may not be a real bash")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	path := filepath.Join(t.TempDir(), "springline.bash")
	if err := os.WriteFile(path, []byte(r.out), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bash, "-n", path).CombinedOutput(); err != nil {
		t.Errorf("bash -n: %v\n%s", err, out)
	}
}

// commandList is the commands the overview lists.
func commandList(t *testing.T) string {
	t.Helper()
	r := run("help")
	var names []string
	for _, line := range strings.Split(r.out, "\n") {
		if strings.HasPrefix(line, "  ") {
			names = append(names, strings.Fields(line)[0])
		}
	}
	return strings.Join(names, " ")
}

func TestOtherShells(t *testing.T) {
	z := run("completion", "zsh")
	if z.code != cli.OK || !strings.Contains(z.out, "bashcompinit\n") || !strings.Contains(z.out, "complete -F _springline springline") {
		t.Errorf("%+v", z)
	}
	f := run("completion", "fish")
	if f.code != cli.OK || !strings.Contains(f.out, "-n '__fish_seen_subcommand_from rate' -l dead\n") ||
		!strings.Contains(f.out, "-a waterway -d 'the area of river") {
		t.Errorf("%s", f.out)
	}
	if strings.Count(f.out, "__fish_use_subcommand") != len(strings.Fields(commandList(t))) {
		t.Error("a command is missing from the fish completion")
	}
	for _, bad := range [][]string{{"completion"}, {"completion", "powershell"}, {"completion", "bash", "zsh"}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}

func TestHelpListsEveryOption(t *testing.T) {
	r := run("help", "thrust")
	if r.code != cli.OK || !strings.Contains(r.out, "\noptions:\n") {
		t.Fatalf("%s", r.out)
	}
	// each option on a line of its own with its default and what it does
	for _, want := range [][2]string{{"  --strength-factor 3 ", "divide the masonry's crushing strength by this"}, {"  --csv ", "write the joints as CSV"}, {"  --axle ", "an axle as POSITION:LOAD"}} {
		found := false
		for _, line := range strings.Split(r.out, "\n") {
			if strings.HasPrefix(line, want[0]) && strings.Contains(line, want[1]) && !strings.Contains(line, "[]") {
				found = true
			}
		}
		if !found {
			t.Errorf("no line for %q in\n%s", want[0], r.out)
		}
	}
	// every command has its help, and asking for it does nothing else
	for _, name := range strings.Fields(commandList(t)) {
		h := run("help", name)
		if h.code != cli.OK || h.err != "" || !strings.Contains(h.out, "usage: springline "+name) {
			t.Errorf("%s: %+v", name, h)
		}
	}
}
