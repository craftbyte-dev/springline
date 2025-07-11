# Changes

## 0.2.2

Added:

- `report` and `stock` take `--vehicle` as well as `--axle`. MEXE is held against the
  vehicle's heaviest axle, the collapse against the whole vehicle rolled across.

Faster:

- The ways a ring can fold are worked out once for its joints, not again for every place
  a load is rolled to, which nearly halves the time of a rating. The answers are the same to the
  last digit.

Fixed:

- Text holding "ft" and "in" before its first "ft", such as `inft`, sent the length
  reader round in circles until the stack ran out. Feet and inches are now read as feet
  then inches, each half a single quantity, and capitals read as well.

## 0.2.1

Fixed:

- On a symmetrical arch a load and its mirror image fail the ring at the same factor, and
  which of them was reported hung on the last bits of a sum, so macOS and Linux named
  different places and hinges. Factors within a part in ten million are now equal, and
  the first wins.
- A crack at the springing was written as -0.00 m.

## 0.2.0

For inspections:

- `cracks` sets the cracks found on a visit against spreading abutments, closing
  abutments and traffic, and names the likeliest cause. A bridge file can keep the last
  inspection and its cracks.
- `stock` sums up many bridge files in one table, the weakest first. `check` reads bridge
  files and says what is wrong with them.
- `report` writes Markdown or JSON as well as plain text, notes shallow or deep fill and
  backing above the crown, and carries the inspection record.

For ratings:

- `rate` tries the dead load at a factor of 1.2 as well as unfactored, and keeps the
  worse. `collapse --dead` multiplies the dead load.
- A bridge file can add its own vehicles, to rate and roll across with the rest.
- `influence` gives the collapse factor at every place along the span.
- `loads` lists what bears on each voussoir.

For strengthening and building:

- `strengthen` works out what a concrete saddle cast over the ring does for it.
- `skew` sets out the courses of a skew arch by the helicoidal method.
- `spandrel` gives the wall thickness that reaches the margins wanted.
- `templates` weighs each stone and warns of one too heavy for the lifting gear.
- `bricks` orders bricks in whole packs and works out the lime and sand for the mortar.
- `waterway` measures the river area under the arch at a flood level.
- `dxf` draws the collapse mechanism and the safest line of thrust on layers of their own.
- `new` starts a bridge file, sizing the ring by Rankine's rule.
- `completion` writes completion for bash, zsh and fish, and `help <command>` lists every
  option.

Fixed:

- The overview lined up badly for commands longer than ten letters.

## 0.1.0

The first version: arch shapes from segmental to catenary and three centred, the ring and
its voussoirs, dead and live loads through the fill, lines of thrust and the safest of
them, the four hinge collapse rolled across the span, MEXE, abutments, piers, spandrel
walls, centering loads, setting out, the mason's templates, brick rings, SVG and DXF
drawings, design by bisection, sensitivity and ratings of common lorries.
