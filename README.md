# Gaia

Gaia is an Ebiten platform game with Circus and Doughnut levels. All PNG assets
and animation frames are loaded before the game starts.

## Run

Run the game from the repository root:

```sh
make run
```

## Controls

- Move Gaia with the left/right arrow keys or `A`/`D`; jump with `Space`, `W`,
  or the up arrow.
- Climb ladders and climbing walls with the up/down arrows (or `W`/`S`); jump
  or walk sideways to let go.
- `F` toggles fullscreen, `M` mutes the sounds. The window can be resized; the
  game always scales its 1280×720 layout to fit.
- Select Circus or Doughnut during gameplay with `1` or `2`.

The levels live in `levels/circus.json` and `levels/doughnut.json`: each
placement is an asset ID, position and scale. Edit them by hand; the game
plays the first frame of each file and never writes to them.

## Playing

Collect stars, donuts and sweets (the counters are top-left) and walk into the
finish prop at the right end of the level: the circus tent finishes Circus and
moves on to Doughnut; the birthday cake finishes the game with a music-box
"Happy Birthday" (Space/Enter replays). Key `1` restarts from Circus, key `2`
jumps to Doughnut. Collected items are runtime-only and never written to the
level files.

Things to play with:

- **Bunnies** hop around and get excited when Gaia comes near. Touch one and
  it becomes a friend that hops along behind Gaia and Alon, across both
  levels; the bunny counter shows how many friends she made.
- **Trampolines and spring pads** launch Gaia (and Alon) high into the clouds.
- **Hoops** (the circus light ring, the donut sign) spin and sparkle when Gaia
  jumps through them, worth 3 bonus stars the first time.
- **Ladders and climbing walls** lead up to treat balconies.
- Treats bob and twinkle, chime on pickup (quick pickups climb the scale) and
  fly into the counter. Alon copies Gaia's jumps and leaps up to her when she
  is somewhere he cannot walk to.

Sound effects are synthesized in code (`internal/sfx`); there are no audio
files. Hebrew text uses the embedded Fredoka font (rounded, with Hebrew; SIL
OFL, `assets/fonts/OFL.txt`).

## Adding atlas sprites

Individual level props are defined in `assets/regions.json` with an ID, display
name, source atlas path, and pixel rectangle. Optional flags: `solid` (landable),
`background` (scenery), `collectible`, `finish`, `bouncy` (trampoline, also
landable), `climbable` (ladder or climbing wall; its top is landable), `ladder`
(a climbable with rungs: stood on at its top rung, climbed facing it), `hoop`, `critter` (drawn
as a hopping bunny instead of a still prop) and `sway` (balloons and flags).
A placement with `"parallax": 0.3` scrolls at 30% of camera speed and is
scenery only (never solid). Add entries there to expose more placeable sprites
without changing the loader.

Characters stand on what you see: the loader measures each solid sprite's
walking surface (skipping grass tufts and glow above it, and the see-through
margins beside it) and the feet of every animation frame, so nothing floats.
Where a sprite's top is covered in opaque leaves and flowers the measurement
cannot tell from the ground, set `"surface_y"` (source pixels from the
sprite's top) to the walking line by hand.

On ladders Gaia uses the `climb-ladder` animation (seen from behind, facing
the ladder) when `assets/animations/gaia/climb-ladder/` exists, laid out like
the other animations (`animation.json` with `"action": "climb-ladder"` and its
frames). Until then she uses the side-on `climb`, which climbing walls keep.

## Checking the levels

`make shots` renders screenshots along both levels into `shots/`, and
`go run ./cmd/shots -scenes -out shots` captures a few scripted moments
(running, jumping, a trampoline, a ladder, both finishes). `go test ./...`
includes a check that every platform, treat and the finish can be reached.