// Package world brings the level's props to life: bunnies that hop about and
// join Gaia's parade when she reaches them, trampolines that squash, hoops
// that spin when she jumps through them, and treats that bob and twinkle.
package world

import (
	"image/color"
	"math"
	"math/rand"
	"sort"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"gaia.com/internal/scene"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	bunnyScale     = 0.6
	bunnyGravity   = 1500.0
	befriendRange  = 56.0
	paradeStart    = 165.0 // trail distance of the first bunny behind Gaia
	paradeSpacing  = 58.0
	trailSpacing   = 3.0
	maxTrailPoints = 900
	gaiaBodyHeight = 112.0
	hoopBonus      = 3
	// FootHalfWidth is how far a bunny's feet reach from its centre: it
	// stands on a surface only while its feet still touch it.
	FootHalfWidth = 10.0
)

// Bunny is one hopping bunny, wild at its spot or a friend in the parade.
type Bunny struct {
	index        int // placement index in the level (-1 once it changed level)
	x, y         float64
	groundY      float64
	homeX        float64
	vx, vy       float64
	airborne     bool
	facingLeft   bool
	hopIn        float64
	squash       float64
	friend       bool
	order        int
	tint         color.RGBA
	celebrateHop float64
}

// Event is something the game should celebrate with sounds and effects.
type Event struct {
	Kind  EventKind
	X, Y  float64
	Bonus int
}

type EventKind int

const (
	NewFriend EventKind = iota
	ThroughHoop
)

type hoop struct {
	since float64 // seconds since Gaia jumped through; <0 never
	done  bool    // bonus already given
}

type point struct {
	x, y     float64
	distance float64
}

type World struct {
	catalog   *assets.Catalog
	rng       *rand.Rand
	time      float64
	bunnyImg  *ebiten.Image
	bunnyFeet float64
	bunnies   []*Bunny // wild bunnies of the current level
	parade    []*Bunny // friends, in joining order (kept across levels)
	pads      map[int]float64
	hoops     map[int]*hoop
	trail     []point
	celebrate bool
	// ground returns the highest walkable height at or below y under x.
	ground func(x, y float64) float64
}

var bunnyTints = []color.RGBA{
	{255, 255, 255, 255}, {255, 236, 210, 255}, {235, 205, 170, 255}, {225, 225, 240, 255}, {255, 225, 235, 255},
}

func New(catalog *assets.Catalog) *World {
	w := &World{catalog: catalog, rng: rand.New(rand.NewSource(3)), pads: map[int]float64{}, hoops: map[int]*hoop{}}
	if s, ok := catalog.Sprite("circus/bunny"); ok {
		w.bunnyImg = s.Image
		w.bunnyFeet = s.FeetRow
	}
	return w
}

// Reset prepares a level: wild bunnies on the surface under their spots,
// the parade (if any) lined up behind Gaia's start position. keepParade is
// false on a new game; ground reports where a bunny stands (see Update).
func (w *World) Reset(frame level.Frame, startX, startY float64, keepParade bool, ground func(x, y float64) float64) {
	w.bunnies = nil
	w.pads = map[int]float64{}
	w.hoops = map[int]*hoop{}
	w.celebrate = false
	w.ground = ground
	if !keepParade {
		w.parade = nil
	}
	// Seed Gaia's trail along the line-up, so each friend already stands on
	// its own spot of the path instead of rushing to her start position.
	w.trail = w.trail[:0]
	lineEnd := startX - paradeStart - paradeSpacing*float64(len(w.parade))
	for x := lineEnd; x < startX; x += trailSpacing {
		w.appendTrailPoint(x, startY)
	}
	w.appendTrailPoint(startX, startY)
	for i, b := range w.parade {
		b.index = -1
		b.x = startX - paradeStart - paradeSpacing*float64(i)
		b.y, b.groundY = startY, startY
		b.airborne, b.vx, b.vy = false, 0, 0
	}
	for index, placement := range frame.Placements {
		sprite, ok := w.catalog.Sprite(placement.AssetID)
		if !ok || placement.Parallax > 0 {
			continue
		}
		if sprite.Critter {
			b := sprite.Image.Bounds()
			x := placement.X + float64(b.Dx())*placement.Scale/2
			feet := placement.Y + sprite.FeetRow*placement.Scale
			if ground != nil {
				// Stand on the surface the bunny was placed on, not a pixel above.
				feet = ground(x, feet-8)
			}
			bunny := &Bunny{
				index: index, x: x, y: feet, groundY: feet,
				homeX: x, hopIn: w.rng.Float64() * 2,
				tint: bunnyTints[index%len(bunnyTints)], facingLeft: index%2 == 0,
			}
			w.bunnies = append(w.bunnies, bunny)
		}
		if sprite.Hoop {
			w.hoops[index] = &hoop{since: -1}
		}
	}
}

// Friends is how many bunnies follow Gaia.
func (w *World) Friends() int { return len(w.parade) }

// Bounced squashes the trampoline at placement index.
func (w *World) Bounced(index int) { w.pads[index] = 0 }

// Celebrate makes the parade jump for joy.
func (w *World) Celebrate() { w.celebrate = true }

// Update moves the bunnies and checks hoops. gx, gy are Gaia's feet;
// ground reports where a bunny would land (the same surfaces Gaia uses).
func (w *World) Update(dt, gx, gy float64, gaiaAirborne bool, frame level.Frame, ground func(x, y float64) float64) []Event {
	var events []Event
	w.time += dt
	w.ground = ground
	for k := range w.pads {
		w.pads[k] += dt
	}
	w.recordTrail(gx, gy)

	wild := w.bunnies[:0]
	for _, b := range w.bunnies {
		if math.Abs(b.x-gx) < befriendRange && gy > b.y-90 && gy < b.y+60 {
			b.friend = true
			b.order = len(w.parade)
			b.celebrateHop = 0
			w.parade = append(w.parade, b)
			events = append(events, Event{Kind: NewFriend, X: b.x, Y: b.y - 40})
			continue
		}
		w.updateWild(b, dt, gx)
		wild = append(wild, b)
	}
	w.bunnies = wild
	for i, b := range w.parade {
		w.updateFriend(b, i, dt)
	}

	if gaiaAirborne {
		for index, h := range w.hoops {
			p := frame.Placements[index]
			cx, cy, r := w.hoopRing(p)
			if math.Hypot(gx-cx, gy-gaiaBodyHeight/2-cy) < r+28 && (h.since < 0 || h.since > 1.2) {
				h.since = 0
				bonus := 0
				if !h.done {
					h.done = true
					bonus = hoopBonus
				}
				events = append(events, Event{Kind: ThroughHoop, X: cx, Y: cy, Bonus: bonus})
			}
		}
	}
	for _, h := range w.hoops {
		if h.since >= 0 {
			h.since += dt
		}
	}
	return events
}

// hoopRing returns the ring's centre and radius in world space.
func (w *World) hoopRing(p level.Placement) (float64, float64, float64) {
	sprite, _ := w.catalog.Sprite(p.AssetID)
	b := sprite.Image.Bounds()
	width, height := float64(b.Dx())*p.Scale, float64(b.Dy())*p.Scale
	return p.X + width/2, p.Y + height*0.38, width * 0.36
}

func (w *World) recordTrail(gx, gy float64) {
	if n := len(w.trail); n > 0 {
		last := w.trail[n-1]
		if math.Hypot(gx-last.x, gy-last.y) < trailSpacing {
			return
		}
	}
	w.appendTrailPoint(gx, gy)
}

func (w *World) appendTrailPoint(x, y float64) {
	p := point{x: x, y: y}
	if n := len(w.trail); n > 0 {
		last := w.trail[n-1]
		p.distance = last.distance + math.Hypot(x-last.x, y-last.y)
	}
	w.trail = append(w.trail, p)
	if len(w.trail) > maxTrailPoints {
		w.trail = w.trail[len(w.trail)-maxTrailPoints:]
	}
}

// trailPoint walks back along Gaia's path by distance d.
func (w *World) trailPoint(d float64) (point, bool) {
	if len(w.trail) == 0 {
		return point{}, false
	}
	first, last := w.trail[0], w.trail[len(w.trail)-1]
	target := last.distance - d
	if target <= first.distance {
		return first, true
	}
	next := sort.Search(len(w.trail), func(i int) bool {
		return w.trail[i].distance >= target
	})
	if next == 0 {
		return first, true
	}
	a, b := w.trail[next-1], w.trail[next]
	span := b.distance - a.distance
	t := (target - a.distance) / span
	return point{x: a.x + (b.x-a.x)*t, y: a.y + (b.y-a.y)*t}, true
}

func (w *World) updateWild(b *Bunny, dt, gx float64) {
	near := math.Abs(b.x-gx) < 320
	w.hop(b, dt)
	if b.airborne {
		return
	}
	b.hopIn -= dt
	if b.hopIn > 0 {
		return
	}
	if near {
		// Excited: face Gaia and bounce up and down.
		b.facingLeft = gx < b.x
		b.vx = 0
		b.vy = -360 - 80*w.rng.Float64()
		b.hopIn = 0.15 + 0.25*w.rng.Float64()
	} else {
		dir := 1.0
		if b.x > b.homeX+30 || b.x > b.homeX-30 && w.rng.Intn(2) == 0 {
			dir = -1
		}
		speed := 60 + 40*w.rng.Float64()
		b.vy = -260 - 60*w.rng.Float64()
		flight := 2 * -b.vy / bunnyGravity
		// Only hop where there is ground at the same height: turn back at a
		// platform's edge, or hop on the spot when both ways drop away.
		switch {
		case w.sameGround(b, b.x+dir*speed*flight):
		case w.sameGround(b, b.x-dir*speed*flight):
			dir = -dir
		default:
			speed = 0
		}
		b.facingLeft = dir < 0
		b.vx = dir * speed
		b.hopIn = 0.6 + 1.6*w.rng.Float64()
	}
	b.airborne = true
	b.squash = -0.15
}

// sameGround reports whether a wild bunny landing at x stays on its surface.
func (w *World) sameGround(b *Bunny, x float64) bool {
	if w.ground == nil {
		return true
	}
	return math.Abs(w.ground(x, b.groundY-1)-b.groundY) < 1
}

// hop advances a wild bunny's ballistic hop and lands it on the surface
// below, like a friend.
func (w *World) hop(b *Bunny, dt float64) {
	if w.ground != nil {
		w.fall(b, dt)
		if !b.airborne {
			b.groundY = b.y
		}
		return
	}
	if b.airborne {
		b.vy += bunnyGravity * dt
		b.x += b.vx * dt
		b.y += b.vy * dt
		if b.y >= b.groundY {
			b.y = b.groundY
			b.airborne = false
			b.vy = 0
			b.squash = 0.2
		}
	}
	b.squash *= math.Exp(-12 * dt)
}

func (w *World) updateFriend(b *Bunny, i int, dt float64) {
	if w.celebrate {
		if !b.airborne {
			b.celebrateHop -= dt
			if b.celebrateHop <= 0 {
				b.vy = -420 - 120*w.rng.Float64()
				b.vx = 0
				b.airborne = true
				b.squash = -0.15
				b.celebrateHop = 0.1 + 0.3*w.rng.Float64()
			}
		}
		w.fall(b, dt)
		return
	}
	target, ok := w.trailPoint(paradeStart + paradeSpacing*float64(i))
	if ok && w.ground != nil {
		// Aim for the surface under that point of Gaia's path, never mid-air.
		target.y = w.ground(target.x, target.y-1)
	}
	if ok && !b.airborne {
		b.hopIn -= dt
		dx, dy := target.x-b.x, target.y-b.y
		if b.hopIn <= 0 && (math.Abs(dx) > 12 || dy < -30) {
			// Hop toward Gaia's path, at most a bunny-sized hop at a time,
			// as high as the spot she was at (a platform, or her own jump).
			tx := b.x + min(max(dx, -170), 170)
			ty := min(b.y, target.y)
			apex := ty - 30
			up := math.Sqrt(2 * bunnyGravity * (b.y - apex))
			t := up/bunnyGravity + math.Sqrt(2*(ty-apex)/bunnyGravity)
			b.vy, b.vx = -up, (tx-b.x)/t
			b.airborne = true
			b.squash = -0.15
			b.hopIn = 0.03
			if math.Abs(dx) > 2 {
				b.facingLeft = dx < 0
			}
		}
	}
	w.fall(b, dt)
}

// fall moves an airborne friend and lands it on the first surface below.
func (w *World) fall(b *Bunny, dt float64) {
	if b.airborne {
		previous := b.y
		b.vy += bunnyGravity * dt
		b.x += b.vx * dt
		b.y += b.vy * dt
		if b.vy >= 0 && w.ground != nil {
			if g := w.ground(b.x, previous); b.y >= g {
				b.y = g
				b.vx, b.vy = 0, 0
				b.airborne = false
				b.squash = 0.2
			}
		}
	}
	b.squash *= math.Exp(-12 * dt)
}

// Draw draws wild bunnies and the parade.
func (w *World) Draw(screen *ebiten.Image, view camera.Camera) {
	for _, b := range w.bunnies {
		w.drawBunny(screen, view, b)
	}
	for i := len(w.parade) - 1; i >= 0; i-- {
		w.drawBunny(screen, view, w.parade[i])
	}
}

func (w *World) drawBunny(screen *ebiten.Image, view camera.Camera, b *Bunny) {
	if w.bunnyImg == nil {
		return
	}
	bounds := w.bunnyImg.Bounds()
	width := float64(bounds.Dx())
	x, y := view.WorldToScreen(b.x, b.y)
	if x < -80 || x > float64(screen.Bounds().Dx())+80 {
		return
	}
	sx := bunnyScale * (1 + b.squash)
	sy := bunnyScale * (1 - b.squash)
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	o.GeoM.Translate(-width/2, -w.bunnyFeet)
	// The sprite faces right; flip for left.
	if b.facingLeft {
		o.GeoM.Scale(-sx, sy)
	} else {
		o.GeoM.Scale(sx, sy)
	}
	o.GeoM.Translate(x, y+1)
	o.ColorScale.ScaleWithColor(b.tint)
	screen.DrawImage(w.bunnyImg, o)
}

// Decorate animates props: treats bob, hoops glow and spin, trampolines
// squash, balloons sway, the finish breathes. Bunny props are drawn by Draw.
func (w *World) Decorate(index int, p level.Placement, sprite assets.Sprite) scene.Transform {
	phase := float64(index) * 1.7
	switch {
	case sprite.Critter:
		return scene.Transform{Hidden: true}
	case sprite.Collectible:
		s := 1 + 0.05*math.Sin(w.time*4+phase)
		return scene.Transform{DY: 6 * math.Sin(w.time*3+phase), ScaleX: s, ScaleY: s, PivotCenter: true, Bright: 1 + 0.12*math.Max(0, math.Sin(w.time*5+phase))}
	case sprite.Hoop:
		t := scene.Transform{PivotCenter: true, Bright: 1.05 + 0.2*(0.5+0.5*math.Sin(w.time*5+phase))}
		if h := w.hoops[index]; h != nil && h.since >= 0 && h.since < 1 {
			t.ScaleX = math.Cos(h.since * 4 * math.Pi)
			if math.Abs(t.ScaleX) < 0.05 {
				t.ScaleX = 0.05
			}
			t.Bright = 1.6 - 0.6*h.since
		}
		return t
	case sprite.Bouncy:
		if age, ok := w.pads[index]; ok && age < 0.8 {
			s := 0.32 * math.Exp(-7*age) * math.Cos(22*age)
			return scene.Transform{ScaleY: 1 - s, ScaleX: 1 + 0.4*s, Bright: 1 + 0.4*math.Max(0, s)}
		}
	case sprite.Sway:
		return scene.Transform{Rotate: 0.05 * math.Sin(w.time*1.6+phase)}
	case sprite.Finish:
		s := 1 + 0.025*math.Sin(w.time*3)
		return scene.Transform{ScaleX: s, ScaleY: s, Bright: 1 + 0.08*(0.5+0.5*math.Sin(w.time*3))}
	}
	return scene.Transform{}
}

// BunnyImage is the bunny sprite (for the HUD counter).
func (w *World) BunnyImage() *ebiten.Image { return w.bunnyImg }
