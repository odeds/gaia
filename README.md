# Gaia

Gaia is an Ebiten platform game with Circus and Doughnut levels. All PNG assets
and animation frames are loaded before the game starts.

## Run

Run the game from the repository root:

```sh
make run
```

## Play on the web

Build the static browser app with Go and Ebitengine's WebAssembly target:

```sh
make web
```

The site is written to `dist/`. The `Deploy to GitHub Pages` workflow builds
and publishes it when changes are pushed to `main` (or when run manually).
In the repository's **Settings → Pages**, set the build and deployment source
to **GitHub Actions**. The project site will then be available at
`https://odeds.github.io/gaia/`.

The web app is installable from the browser's built-in install controls and
caches its game files for offline play after its first successful load. It
needs a network connection for that initial load.

## Controls

- Move Gaia with the left/right arrow keys or `A`/`D`; jump with `Space`, `W`,
  or the up arrow. Press jump again in mid-air for a double jump (with a flip).
- Climb ladders and climbing walls with the up/down arrows (or `W`/`S`); jump
  or walk sideways to let go.
- On touch screens, drag horizontally to move and vertically to climb; tap and
  release to jump. Swipe up also jumps when Gaia is not climbing.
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
"Happy Birthday" (Space/Enter or a tap replays). Key `1` restarts from Circus,
key `2` jumps to Doughnut. Collected items are runtime-only and never written
to the level files.

Things to play with:

- **Bunnies** hop around and get excited when Gaia comes near. Touch one and
  it becomes a friend that hops along behind Gaia and Alon, across both
  levels; the bunny counter shows how many friends she made.
- The bar along the top shows how far it is to the finish. The finish screen
  shows how many of the level's treats were collected, with fireworks.
- **Trampolines and spring pads** launch Gaia (and Alon) high into the clouds,
  trailing glitter.
- **Gliding platforms** drift back and forth or rise and sink like lifts; stand
  on one and it carries you to the treats along its path.
- **Double jump**: a second jump in mid-air, with a flip (Alon copies it).
  Every level can still be finished with single jumps.
- **Hoops** (the circus light ring, the donut sign) spin and sparkle when Gaia
  jumps through them, worth 3 bonus stars the first time.
- **Ladders and climbing walls** lead up to treat balconies.
- Treats bob and twinkle, chime on pickup (quick pickups climb the scale) and
  fly into the counter; every 5 in a quick row is cheered. Alon copies Gaia's jumps and leaps up to her when she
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
scenery only (never solid). A solid placement with `"move_seconds": 4` glides
from its position by `"move_x"`/`"move_y"` pixels and back every 4 seconds,
easing at both ends; whoever stands on it rides along. Keep treats, hoops and
bunnies off gliding platforms (put treats along their path instead). Add entries there to expose more placeable sprites
without changing the loader.

Characters stand on what you see: the loader measures each solid sprite's
walking surface (skipping grass tufts and glow above it, and the see-through
margins beside it) and the feet of every animation frame, so nothing floats.
Where a sprite's top is covered in opaque leaves and flowers the measurement
cannot tell from the ground, set `"surface_y"` (source pixels from the
sprite's top) to the walking line by hand.

On ladders Gaia climbs facing the ladder, seen from behind (the
`climb-ladder` animation); on climbing walls she uses the side-on `climb`.
A character without a `climb-ladder` animation uses `climb` on ladders too.

## Checking the levels

`make shots` renders screenshots along both levels into `shots/`, and
`go run ./cmd/shots -scenes -out shots` captures a few scripted moments
(running, jumping, a trampoline, ladders and a climbing wall, both finishes). `go test ./...`
includes a check that every platform, treat and the finish can be reached.