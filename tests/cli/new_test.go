package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestNewBridgeFile(t *testing.T) {
	r := run("new", "--span", "8 m", "--rise", "2 m", "--name", "Mill Lane")
	if r.code != cli.OK || !strings.HasPrefix(r.out, "{\n  \"name\": \"Mill Lane\",\n  \"arch\": {\n    \"shape\": \"segmental\"") {
		t.Fatalf("%+v", r)
	}
	// Rankine on a 5 m radius is 428 mm, built as 450
	if !strings.Contains(r.out, `"thickness": "450 mm"`) {
		t.Errorf("%s", r.out)
	}
	// the crown of a semi-ellipse is flatter than its springings: 8 m radius, 541 mm, 550
	if e := run("new", "--span", "8", "--rise", "2", "--shape", "elliptical"); !strings.Contains(e.out, `"thickness": "550 mm"`) {
		t.Errorf("%s", e.out)
	}
	// a pointed arch has no rise to give, and a thickness given is kept
	p := run("new", "--span", "6 m", "--shape", "pointed", "--thickness", "380 mm")
	if p.code != cli.OK || strings.Contains(p.out, `"rise"`) || !strings.Contains(p.out, `"thickness": "380 mm"`) {
		t.Errorf("%+v", p)
	}
}

func TestNewFileIsOneTheOtherCommandsRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "canal.json")
	// a 6.25 m radius gives 478 mm by the rule
	w := run("new", "--span", "10 m", "--rise", "2.5 m", "--name", "Canal Bridge", "--out", path)
	if w.code != cli.OK || w.out != "wrote "+path+": a segmental arch of 10.000 m with a 500 mm ring\n" {
		t.Fatalf("%+v", w)
	}
	if r := run("ring", path); r.code != cli.OK || !strings.HasPrefix(r.out, "Canal Bridge\n") {
		t.Errorf("%+v", r)
	}
	// it will not write over a file
	before, _ := os.ReadFile(path)
	again := run("new", "--span", "4 m", "--rise", "1 m", "--out", path)
	after, _ := os.ReadFile(path)
	if again.code != cli.Failed || !strings.Contains(again.err, "is there already") || string(before) != string(after) {
		t.Errorf("%+v", again)
	}
	for _, bad := range [][]string{{"new"}, {"new", "--span", "8", "--shape", "horseshoe", "--rise", "2"}, {"new", "--span", "8", "--rise", "5"}, {"new", "--span", "8", "--rise", "2", "b.json"}} {
		if r := run(bad...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
