// Command shots renders screenshots of the levels for visual QA:
//
//	go run ./cmd/shots -out /tmp/shots -level circus -step 1100
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"gaia.com/internal/game"
	"gaia.com/internal/level"
)

func main() {
	out := flag.String("out", "shots", "output directory")
	levelID := flag.String("level", "", "only this level (circus or doughnut)")
	step := flag.Float64("step", 1100, "distance between shots along the level")
	width := flag.Float64("width", 18200, "max level width to cover")
	frames := flag.Int("frames", 90, "updates to simulate before each shot")
	scenes := flag.Bool("scenes", false, "instead: a few scripted moments (running, jumping, the finish)")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	var shots []game.Shot
	if *scenes {
		shots = []game.Shot{
			{Level: level.CircusID, X: 600, Frames: 100, Right: true, Name: "scene-run"},
			{Level: level.CircusID, X: 700, Frames: 75, JumpAt: 64, Name: "scene-jump-rise"},
			{Level: level.CircusID, X: 700, Frames: 104, JumpAt: 64, Name: "scene-jump-fall"},
			{Level: level.CircusID, X: 2990, Frames: 112, Right: true, JumpAt: 80, Name: "scene-trampoline"},
			{Level: level.CircusID, X: 5480, Frames: 140, Up: true, Name: "scene-climb"},
			{Level: level.CircusID, X: 5480, Frames: 88, Down: true, HoldFrom: 60, Name: "scene-climb-mid"},
			{Level: level.CircusID, X: 6248, Frames: 200, Up: true, Name: "scene-climb-star-ladder"},
			{Level: level.DoughnutID, X: 5453, Frames: 200, Up: true, Name: "scene-climb-candy-ladder"},
			{Level: level.DoughnutID, X: 5453, Frames: 88, Down: true, HoldFrom: 60, Name: "scene-climb-candy-ladder-mid"},
			{Level: level.DoughnutID, X: 6253, Frames: 200, Up: true, Name: "scene-climb-wall"},
			{Level: level.CircusID, X: 940, Frames: 90, Name: "scene-light-platform"},
			{Level: level.CircusID, X: 700, Frames: 86, JumpAt: 64, JumpAgainAt: 78, Name: "scene-double-jump"},
			{Level: level.CircusID, X: 9380, Frames: 200, Name: "scene-glide-cloud"},
			{Level: level.CircusID, X: 9990, Frames: 200, Name: "scene-lift-cloud"},
			{Level: level.DoughnutID, X: 9580, Frames: 200, Name: "scene-glide-doughnut"},
			{Level: level.CircusID, X: 16550, Frames: 240, Right: true, Name: "scene-finish-circus"},
			{Level: level.DoughnutID, X: 17150, Frames: 420, Right: true, Name: "scene-finish-birthday"},
		}
	}
	for _, id := range []string{level.CircusID, level.DoughnutID} {
		if *scenes || *levelID != "" && *levelID != id {
			continue
		}
		for x := 220.0; x < *width; x += *step {
			shots = append(shots, game.Shot{Level: id, X: x, Frames: *frames, Name: fmt.Sprintf("%s-%05.0f", id, x)})
		}
	}
	if err := game.RunShots(*out, shots); err != nil {
		log.Fatal(err)
	}
}
