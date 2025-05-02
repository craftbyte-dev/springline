package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
	"github.com/craftbyte-dev/springline/version"
)

type result struct {
	code     int
	out, err string
}

func run(argv ...string) result {
	var out, errOut strings.Builder
	code := cli.Run(argv, strings.NewReader(""), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

const millLane = `{
  "name": "Mill Lane Bridge",
  "arch": {"shape": "segmental", "span": "8 m", "rise": "2 m"},
  "ring": {"thickness": "450 mm", "width": "6 m", "masonry": "sandstone"},
  "fill": {"depth": "500 mm", "material": "granular", "surfacing": "100 mm"},
  "analysis": {"voussoirs": 24}
}`

// bridgeFile writes a bridge file to a temporary folder and returns its path.
func bridgeFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bridge.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestVersionAndHelp(t *testing.T) {
	if r := run("--version"); r.code != cli.OK || r.out != "springline "+version.Number+"\n" {
		t.Errorf("%+v", r)
	}
	if r := run("help"); r.code != cli.OK || !strings.Contains(r.out, "  ring ") {
		t.Errorf("%+v", r)
	}
	if r := run("help", "ring"); r.code != cli.OK || !strings.Contains(r.out, "usage: springline ring") {
		t.Errorf("%+v", r)
	}
	if r := run("help", "fly"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run(); r.code != cli.Usage || !strings.Contains(r.err, "commands:") {
		t.Errorf("%+v", r)
	}
	if r := run("fly"); r.code != cli.Usage || !strings.Contains(r.err, `no command "fly"`) {
		t.Errorf("%+v", r)
	}
	if r := run("ring", "-h"); r.code != cli.OK || !strings.Contains(r.out, "usage: springline ring") {
		t.Errorf("%+v", r)
	}
}

func TestRing(t *testing.T) {
	path := bridgeFile(t, millLane)
	r := run("ring", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"Mill Lane Bridge", "segmental", "8.000 m", "1 in 4.0 of the span", "radius", "5.000 m", "450 mm", "1 in 18", "sandstone", "2.950 m above"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("no %q in\n%s", want, r.out)
		}
	}
	list := run("ring", "--voussoirs", path)
	if lines := strings.Count(list.out, "\n"); lines != strings.Count(r.out, "\n")+1+1+24 {
		t.Errorf("%d lines:\n%s", lines, list.out)
	}
	// options may follow the file
	if after := run("ring", path, "--voussoirs"); after.out != list.out {
		t.Error("an option after the file")
	}
}

func TestRingMistakes(t *testing.T) {
	if r := run("ring"); r.code != cli.Usage || !strings.Contains(r.err, "give one bridge file, not 0") {
		t.Errorf("%+v", r)
	}
	if r := run("ring", "--colour", "x"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("ring", filepath.Join(t.TempDir(), "none.json")); r.code != cli.Failed || !strings.Contains(r.err, "cannot read") {
		t.Errorf("%+v", r)
	}
	bad := bridgeFile(t, `{"arch": {"span": "8 m"}}`)
	if r := run("ring", bad); r.code != cli.Failed || !strings.Contains(r.err, "arch.rise: is needed") {
		t.Errorf("%+v", r)
	}
}

func TestRingOfASkewArch(t *testing.T) {
	r := run("ring", bridgeFile(t, strings.Replace(millLane, `"rise": "2 m"`, `"rise": "2 m", "skew": "20"`, 1)))
	if r.code != cli.OK || !strings.Contains(r.out, "skew") || !strings.Contains(r.out, "20.0°") || !strings.Contains(r.out, "8.513 m along the road") {
		t.Errorf("%+v", r)
	}
}
