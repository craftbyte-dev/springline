# springline

springline works out masonry arch bridges: the shape of the ring, the line of thrust in it,
the load that would fail it, what the old MEXE method allows over it, and the abutments,
spandrel walls and piers that hold it up. It also does the building side: setting out
tables, the mason's cutting templates for each voussoir, brick rings, the loads on the
centering, and what a concrete saddle would do for a weak ring.

It is one Go program, needing nothing beyond the standard library. Each bridge is a small
JSON file.

## Install

```sh
go install github.com/craftbyte-dev/springline/cmd/springline@latest
```

Go 1.23 or later.

## A first bridge

```sh
springline new --span 8m --rise 2m --name "Mill Lane Bridge" --out mill-lane.json
springline report mill-lane.json
```

`new` sizes the ring by Rankine's rule from the radius of the soffit at the crown. Edit the
file for the bridge you have; `springline help files` lists every field. A full example:

```json
{
  "name": "Mill Lane Bridge",
  "arch": {"shape": "segmental", "span": "8 m", "rise": "2 m"},
  "ring": {"thickness": "450 mm", "width": "6 m", "masonry": "sandstone"},
  "fill": {"depth": "500 mm", "material": "granular", "surfacing": "100 mm", "road": "asphalt"},
  "analysis": {"voussoirs": 24},
  "abutment": {"height": "2.5 m", "base": "3 m", "top": "2 m", "friction": 0.75}
}
```

Quantities carry their units: `450 mm`, `8 m`, `10ft 6in`, `11.5 t`, `18 kN/m3`, `20 deg`.
A bare number is taken in metres, kN, kN/m3, degrees or kPa.

```
$ springline report mill-lane.json
Mill Lane Bridge
================
segmental arch, 8.000 m span rising 2.000 m, ring 450 mm (1 in 18)
dead load: geometric factor of safety 45.26
MEXE: modified axle load 22.2 t
collapse: a 11.5 t axle fails the ring 4.01 times over, at 6.000 m
abutments: overturning 2.50, sliding 1.97
nothing found wanting
```

## Commands

| command | what it does |
| --- | --- |
| `report` | every check at once, as text, `--markdown` or `--json` |
| `ring`, `shapes`, `loads` | the arch's shape and weight, other shapes on the same span, the load on each voussoir |
| `thrust`, `spread` | the line of thrust, the safest one, and the cracks moving abutments open |
| `collapse`, `influence` | the load that fails the ring by four hinges, and the factor at every place on the span |
| `rate`, `compare`, `mexe` | which lorries may cross, and the MEXE method beside the mechanism |
| `design`, `sensitivity`, `strengthen` | the thinnest ring for a load, which inputs matter, a concrete saddle |
| `abutment`, `pier`, `spandrel` | what holds the ring up, and how thick the spandrel walls need to be |
| `cracks` | which cause best explains the cracks found on an inspection |
| `waterway` | the river area under the arch at a flood, and the air left |
| `setout`, `templates`, `bricks`, `centering` | building it: heights, voussoir templates, brick rings, the centering |
| `skew` | the courses of a skew arch by the helicoidal method |
| `draw`, `dxf` | the elevation as SVG or DXF, with the line of thrust or the mechanism |
| `stock`, `check` | many bridge files at once |
| `new`, `completion` | a starting bridge file, and shell completion |

`springline help <command>` lists a command's options.

## Exit codes

- 0: the command ran and nothing was found wanting
- 1: a file could not be read or a result could not be found
- 2: the command line was wrong
- 3: the command ran and found the bridge wanting

So a script can tell a weak bridge from a broken file.

## What the numbers mean

The mechanism analysis is Heyman's: masonry is taken to have no tensile strength, ample
compressive strength and no sliding, so the ring fails only by hinges forming where the
line of thrust reaches a face. The collapse factor is the multiple of the load that forms
four hinges. `rate` wants a factor of 3.3 by default, the product of 1.5 on the live load,
1.1 on the analysis and 2.0 on the masonry, and tries the dead load at 1.0 and 1.2,
keeping the worse.

The geometric factor is how much thicker the ring is than the thinnest that holds a line of
thrust under the dead load alone. Below 1 the ring cannot stand, and springline says so
rather than working out anything else.

Wheel loads spread through the road and fill at the angles given, and across the barrel
over a strip of 1.8 m plus the fill depth, never more than the barrel.

Each vehicle in `rate` is rolled across on its own. A heavy artic with its axles spread
out can pass where a shorter, lighter lorry does not, so the heaviest vehicle allowed is
not a weight limit for every lighter one.

This is a tool for an engineer who knows these methods and their limits. It is not an
assessment on its own.

## Examples

`examples/` holds four bridges: a stone road bridge in good order, a brick canal bridge
with an inspection record and a farm vehicle of its own, a pointed packhorse bridge, and a
skewed railway overbridge. CI runs each through the command line.

## Developing

```sh
go test ./...
go vet ./...
```

Tests live in `tests/`, one folder for each package, as external test packages.
