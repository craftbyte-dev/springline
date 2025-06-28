// Package examples_test runs the example bridges through the command line, so the files
// the README points people to always read and always say what it says they say.
package examples_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
	"github.com/craftbyte-dev/springline/config"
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

func examples(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "examples", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	sort.Strings(paths)
	return paths
}

// what each example's report comes to, and a line it must hold
var reports = map[string]struct {
	code int
	says string
}{
	"canal-bridge.json":       {cli.Findings, "MEXE allows 7.8 t, less than 11.5 t"},
	"mill-lane.json":          {cli.OK, "abutments: overturning"},
	"packhorse.json":          {cli.Findings, "note: only 250 mm of fill over the crown"},
	"railway-overbridge.json": {cli.OK, "skewed 20.0°; the ring is analysed on the square span"},
}

func TestEveryExampleReads(t *testing.T) {
	paths := examples(t)
	if len(paths) != len(reports) {
		t.Errorf("%d examples, %d reports expected", len(paths), len(reports))
	}
	for _, p := range paths {
		if _, err := config.Read(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	r := run(append([]string{"check"}, paths...)...)
	if r.code != cli.OK || strings.Count(r.out, " arch of ") != len(paths) {
		t.Errorf("%+v", r)
	}
	quiet := run(append([]string{"check", "--quiet"}, paths...)...)
	if strings.Contains(quiet.out, "Mill Lane") || !strings.Contains(quiet.out, "Packhorse Bridge") {
		t.Errorf("quiet: %s", quiet.out)
	}
}

func TestExampleReports(t *testing.T) {
	for _, p := range examples(t) {
		want, ok := reports[filepath.Base(p)]
		if !ok {
			t.Errorf("%s has no report expected of it", p)
			continue
		}
		r := run("report", p)
		if r.code != want.code || !strings.Contains(r.out, want.says) {
			t.Errorf("%s: exit %d, want %d, saying %q:\n%s%s", p, r.code, want.code, want.says, r.out, r.err)
		}
	}
}

func TestTheCanalBridgeRecords(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "canal-bridge.json")
	c := run("collapse", "--vehicle", "tractor and trailer", "--step", "0.5", path)
	if c.code != cli.OK || !strings.Contains(c.out, "under a tractor and trailer of 17.0 t") {
		t.Errorf("%+v", c)
	}
	k := run("cracks", path)
	if k.code != cli.OK || !strings.Contains(k.out, "the likeliest cause is the abutments spreading apart") {
		t.Errorf("%+v", k)
	}
}

func TestCheckFindsWhatIsWrong(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte(`{"arch": {"span": "8 m"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	good := examples(t)[0]
	r := run("check", good, broken, filepath.Join(dir, "missing.json"))
	if r.code != cli.Failed || !strings.Contains(r.out, "broken.json: bridge file") || !strings.Contains(r.err, "2 of 3 bridge files cannot be read") {
		t.Errorf("%+v", r)
	}
	if r := run("check"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}
