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
	if !strings.Contains(thin.out, "for 2.00 against overturning and 1.50 against sliding the walls want ") {
		t.Errorf("%s", thin.out)
	}
	// built to what it says, the walls have the margin
	built := thin.out[strings.Index(thin.out, ", built ")+len(", built "):]
	built = built[:strings.Index(built, ",")]
	if again := run("spandrel", "--thickness", built, path); again.code != cli.OK {
		t.Errorf("walls built %s: %+v", built, again)
	}
	for _, bad := range [][]string{{"--thickness", "thin"}, {"--surcharge", "heavy"}, {"--sliding", "0"}} {
		if r := run(append(append([]string{"spandrel"}, bad...), path)...); r.code != cli.Usage {
			t.Errorf("%v: %+v", bad, r)
		}
	}
}
