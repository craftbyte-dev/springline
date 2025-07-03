package cli

import (
	"fmt"

	"github.com/craftbyte-dev/springline/config"
	"github.com/craftbyte-dev/springline/skew"
	"github.com/craftbyte-dev/springline/units"
)

func init() {
	register("skew", command{
		summary: "the courses of a skew arch set out by the helicoidal method",
		usage:   "springline skew [--course 75 mm] <bridge.json>",
		run:     skewCommand,
	})
}

func skewCommand(e env, args []string) error {
	fs := flags("skew")
	courseText := fs.String("course", "75 mm", "the width of a course, a brick on edge or a stone and its joint")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	course, err := units.Parse(*courseText, units.Length)
	if err != nil || !(course > 0) {
		return usagef("--course expects a length such as 75 mm, not %q", *courseText)
	}
	b, err := config.Read(path)
	if err != nil {
		return err
	}
	if b.Skew == 0 {
		fmt.Fprintf(e.stdout, "%s is square: its beds run along the barrel, parallel to the springings\n", b.Name)
		return nil
	}
	s, err := skew.SetOut(b.Shape, b.Skew, course)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "%s, skewed %s\n", b.Name, units.Degrees(s.Angle))
	fmt.Fprintf(e.stdout, "span %s square, %s along the road\n", units.Metres(s.Square), units.Metres(s.Along))
	fmt.Fprintf(e.stdout, "each face's springings lie %s apart along the barrel\n", units.Metres(s.Offset))
	fmt.Fprintf(e.stdout, "the soffit laid flat is %s round by %s along\n", units.Metres(s.Soffit), units.Metres(b.Loads.Ring.Width))
	fmt.Fprintf(e.stdout, "bed joints at %s to the springing line, square to the face line on the soffit\n", units.Degrees(s.Coursing))
	fmt.Fprintf(e.stdout, "%d courses of %s meet each face, along %s of face line\n", s.Courses, units.Millimetres(course), units.Metres(s.Face))
	if s.Hard() {
		fmt.Fprintf(e.stdout, "a skew past %d degrees twists its courses hard across the ring; the beds at the springings lean far from square to the thrust\n", skew.Hard)
		return errFindings
	}
	return nil
}
