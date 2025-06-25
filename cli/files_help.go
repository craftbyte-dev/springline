package cli

// filesHelp describes the bridge file, for `springline help files`.
const filesHelp = `The bridge file is JSON. Quantities are written with their units, such as
"450 mm", "8 m", "19 kN/m3" or "35 deg"; a bare number is metres, kilonewtons, kN/m3,
degrees or kPa as the field asks.

  name                   what to call the bridge
  arch.shape             segmental, semicircular, pointed, elliptical, parabolic,
                         catenary or three-centred
  arch.span              the clear span at the springings
  arch.rise              the rise of the soffit at the crown (not for semicircular
                         or pointed)
  arch.radius            the radius of the two arcs of a pointed arch, the span if left
  arch.skew              the angle between the road and the square across the span
  ring.thickness         square to the soffit
  ring.width             the width of the barrel, 1 m if left out
  ring.masonry           granite, limestone, sandstone, rubble, engineering brick,
                         common brick or concrete
  ring.unitWeight        over the masonry's own figure
  ring.strength          the crushing strength, or ring.unitStrength with
                         ring.mortarStrength to work it out
  ring.mortarLoss        depth of mortar lost from the soffit joints
  fill.depth             from the road to the back of the ring at the crown
  fill.material          granular, rubble, clay or mass concrete
  fill.unitWeight        over the fill's own figure
  fill.surfacing         thickness of the road, part of the depth
  fill.road              asphalt, setts, gravel or concrete
  fill.dispersal         the angle from the vertical a wheel load spreads at
  fill.roadDispersal     the angle it spreads at through the surfacing, if not the same
  fill.backing           height above the springings of solid masonry in the haunches
  analysis.voussoirs     how many pieces the ring is analysed in, 24 if left out
  analysis.effectiveWidth  the width of barrel that carries one axle
  mexe.barrel, mexe.fill, mexe.condition, mexe.joints.width, mexe.joints.pointing,
  mexe.joints.mortar     the factors of the MEXE method
  abutment.height, abutment.base, abutment.top, abutment.masonry, abutment.friction,
  abutment.bearing, abutment.backing   the abutments each springing stands on
  vehicles               more vehicles to rate and roll across, each with a name, its
                         axles front first and the gaps between them:
                         {"name": "milk tanker", "axles": ["7 t", "11.5 t", "8 t"],
                          "gaps": ["3.4 m", "1.35 m"]}
  inspection.date, inspection.by, inspection.notes
                         the last visit, the date written 2025-03-04
  inspection.cracks      the cracks found then, as POSITION:FACE, such as "2.1 m:soffit"
`
