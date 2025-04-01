package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/cli"
)

func TestSpandrelWalls(t *testing.T) {
	path := bridgeFile(t, millLane)
	// as plain gravity walls, those by the springings need to be thick: the margin grows
	// with the square of the thickness
	r := run("spandrel", "--thickness", "1500 mm", path)
	if r.code != cli.OK || strings.Count(r.out, " m ") < 9 {
		t.Fatalf("%+v", r)
	}
	thin := run("spandrel", path)
	if thin.code != cli.Findings || !strings.Contains(thin.out, "has only 0.41 against overturning") {
		t.Errorf("%+v", thin)
	}
	for _, bad := range [][]string{{"--thickness", "thin"}, {"--surcharge", "heavy"}} {
		if r := run(append(append([]string{"spandrel"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
