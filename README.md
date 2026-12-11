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
- Select Circus or Doughnut during gameplay with `1` or `2`.
- Press `Tab` to toggle the in-game level editor.
- In the editor, click an asset in the right-hand list, then click in the
  level view to place it. Right-click near a placement to remove it.
- Use the editor's frame buttons or left/right arrow keys to select timeline
  frames; use `+ FRAME` or `N` to duplicate the current scene into a new frame.
- Scroll over the asset list to browse the available sprites.

Edits are autosaved to `levels/circus.json` and `levels/doughnut.json`. Each
timeline frame stores a complete set of asset IDs, positions, and scales;
character animation frames remain in the asset catalog.

## Adding atlas sprites

The original art atlases are available in the editor as whole-image assets.
Individual level props are defined in `assets/regions.json` with an ID, display
name, source atlas path, and pixel rectangle. Add entries there to expose more
placeable sprites without changing the loader or editor.