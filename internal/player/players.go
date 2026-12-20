package player

import (
	"fmt"
	"math"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	spriteScale   = 0.68
	climbScale    = 0.8 // climb frames are drawn larger inside their 256px cells
	gaiaMoveSpeed = 280.0
	alonMoveSpeed = 340.0
	JumpVelocity  = -640.0
	// DoubleJumpVelocity is the second, mid-air jump (with a flip).
	DoubleJumpVelocity = -600.0
	BounceVelocity     = -1020.0
	Gravity            = 1500.0
	MoveSpeed          = gaiaMoveSpeed
	climbSpeed         = 210.0
	groundAccel        = 2600.0 // run speed picks up in about a tenth of a second
	groundBrake        = 3400.0
	airAccel           = 1700.0
	spinSeconds        = 0.42 // the double jump's flip
	stepSeconds        = 0.24 // a puff of dust every this many seconds of running
	// GroundInset: the fallback floor sits this far above the bottom of the
	// level. Characters stand on the ground sprites above it; the floor only
	// catches them where a level has no ground.
	GroundInset    = 100.0
	footHalfWidth  = 16.0 // how far past an edge the centre may be and still stand on it
	coyoteTime     = 0.1  // grace period to jump after walking off an edge
	jumpBufferTime = 0.12 // a jump pressed just before landing still counts
	followDistance = 95.0
	BodyHeight     = 112.0 // Gaia's drawn height, for pickups and hoops
	animationFPS   = 10.0
	startX         = 220.0
	// ladderClimb is the climb seen from behind, facing the ladder. Until a
	// character has one, ladders use the side-on "climb" (for walls).
	ladderClimb = "climb-ladder"
)

// JumpApex is how high a normal jump lifts the feet.
func JumpApex() float64 { return JumpVelocity * JumpVelocity / (2 * Gravity) }

// BounceApex is how high a trampoline launch lifts the feet.
func BounceApex() float64 { return BounceVelocity * BounceVelocity / (2 * Gravity) }

// Input is what the player is pressing this frame.
type Input struct {
	Left, Right, Up, Down bool
	Jump                  bool // Space pressed this frame
	UpPressed             bool // Up/W pressed this frame: jumps unless on a ladder
}

type actor struct {
	x, y, vx, vy float64
	facingLeft   bool
	onGround     bool
	climbing     bool
	animation    string
	animSeconds  float64
	airSeconds   float64
	squash       float64 // >0 squashed (landing), <0 stretched (take-off)
	leaping      bool    // Alon's catch-up leap: horizontal speed is fixed
	jumpDelay    float64 // Alon copies Gaia's jumps after this delay
	stuckSeconds float64 // Alon: time Gaia has been somewhere he can't walk to
	doubleUsed   bool    // the mid-air jump is spent until landing
	spin         float64 // seconds since the double jump's flip started; <0 none
	doubleDelay  float64 // Alon copies Gaia's double jump after this delay
	lean         float64 // radians, leaning into the run
	ride         int     // placement index + 1 of the gliding platform stood on; 0 none
}

func (a *actor) setAnimation(animation string) {
	if a.animation == animation {
		return
	}
	a.animation = animation
	a.animSeconds = 0
}

// Bounce reports a character landing on a trampoline.
type Bounce struct {
	Index int
	X, Y  float64
	Gaia  bool
}

// Events reports what happened during an update, for sounds and effects.
type Events struct {
	Jumped       bool
	DoubleJumped bool
	Landed       bool
	LandX, LandY float64
	LandSpeed    float64 // how fast Gaia was falling when she landed
	Stepped      bool    // a running footstep (dust)
	Bounces      []Bounce
}

type Players struct {
	catalog           *assets.Catalog
	gaia              actor
	alon              actor
	jumpBuffer        float64
	shadow            *ebiten.Image
	clock             float64 // seconds since the level started: gliding platforms
	lastClock         float64 // the clock one update ago
	stepIn            float64
	surfaceCache      []surface
	surfacePlacements *level.Placement
	surfaceCount      int
	surfaceClock      float64
	surfaceLastClock  float64
	surfaceCacheValid bool
	indexedPlacements *level.Placement
	indexedCount      int
	placementIndexSet bool
	movingSurfaces    []movingSurface
	ladderPlacements  []placementEntry
}

func New(catalog *assets.Catalog) (*Players, error) {
	for _, animation := range [][2]string{
		{"gaia", "idle"}, {"gaia", "run"}, {"gaia", "jump"}, {"gaia", "climb"},
		{"alon", "idle"}, {"alon", "follow"}, {"alon", "jump"},
	} {
		if _, ok := catalog.Animation(animation[0], animation[1]); !ok {
			return nil, fmt.Errorf("required player animation %s/%s is missing", animation[0], animation[1])
		}
	}
	p := &Players{catalog: catalog, shadow: shadowImage()}
	p.Reset(&level.Level{Height: level.DefaultHeight}, level.Frame{})
	return p, nil
}

// Reset puts both characters back at the level start, standing on the
// ground there.
func (p *Players) Reset(currentLevel *level.Level, frame level.Frame) {
	gaiaX, alonX := startX, startX-followDistance
	p.clock, p.lastClock = 0, 0
	p.gaia = actor{x: gaiaX, y: p.surfaceBelow(gaiaX, 0, currentLevel, frame), onGround: true, animation: "idle", spin: -1}
	p.alon = actor{x: alonX, y: p.surfaceBelow(alonX, 0, currentLevel, frame), onGround: true, animation: "idle", spin: -1}
	p.jumpBuffer = 0
}

// Clock is the level time that drives gliding platforms; the renderer and
// the bunnies use it too, so everyone sees each platform in the same place.
func (p *Players) Clock() float64 { return p.clock }

// tick advances the level clock and carries anyone standing on a gliding
// platform along with it.
func (p *Players) tick(delta float64, frame level.Frame) {
	previous := p.clock
	p.lastClock = previous
	p.clock += delta
	for _, a := range []*actor{&p.gaia, &p.alon} {
		if !a.onGround || a.ride == 0 || a.ride > len(frame.Placements) {
			continue
		}
		placement := frame.Placements[a.ride-1]
		x0, y0 := placement.Offset(previous)
		x1, y1 := placement.Offset(p.clock)
		a.x += x1 - x0
		a.y += y1 - y0
	}
}

// Teleport drops both characters at x (Gaia) and just behind her (Alon),
// falling from y. Used by the screenshot tool.
func (p *Players) Teleport(x, y float64) {
	p.gaia = actor{x: x, y: y, animation: "idle", spin: -1}
	p.alon = actor{x: x - followDistance, y: y, animation: "idle", spin: -1}
}

// Idle keeps both characters standing (used while the celebration plays);
// they still finish any fall so nobody freezes in mid-air.
func (p *Players) Idle(delta float64, currentLevel *level.Level, frame level.Frame) {
	p.tick(delta, frame)
	for _, a := range []*actor{&p.gaia, &p.alon} {
		a.vx = 0
		a.lean *= math.Exp(-10 * delta)
		a.advanceSpin(delta)
		a.climbing = false
		p.updateVertical(a, currentLevel, frame, delta, nil, false)
		if a.onGround {
			a.setAnimation("idle")
		}
		a.animSeconds += delta
		a.squash *= math.Exp(-10 * delta)
	}
}

func (p *Players) Update(delta float64, in Input, currentLevel *level.Level, frame level.Frame) Events {
	var events Events
	if delta <= 0 {
		return events
	}
	delta = min(delta, 1.0/20)
	p.tick(delta, frame)
	g := &p.gaia

	move := 0.0
	if in.Left {
		move--
	}
	if in.Right {
		move++
	}
	if move != 0 {
		g.facingLeft = move < 0
	}
	ladder, onLadder := p.ladderAt(g, frame)
	jumpPressed := in.Jump || in.UpPressed && !onLadder
	if jumpPressed {
		p.jumpBuffer = jumpBufferTime
	} else {
		p.jumpBuffer = max(0, p.jumpBuffer-delta)
	}
	if !g.climbing && onLadder && (in.Up && g.y > ladder.top+4 || in.Down && g.onGround && math.Abs(g.y-ladder.top) < 2) {
		g.climbing = true
		g.onGround = false
		g.vy = 0
		g.vx = 0
		g.doubleUsed = false
		g.spin = -1
	}

	previousX := g.x
	if g.climbing {
		p.climb(g, in, ladder, onLadder, move, delta, currentLevel, frame)
	} else {
		g.vx = accelerate(g.vx, move*gaiaMoveSpeed, g.onGround, delta)
		g.x += g.vx * delta
	}
	if limit := min(max(g.x, 20), float64(currentLevel.Width)-20); limit != g.x {
		g.x, g.vx = limit, 0
	}
	gaiaMoving := math.Abs(g.x-previousX) > 0.01 && move != 0 || math.Abs(g.vx) > 60

	if !g.climbing && p.jumpBuffer > 0 && (g.onGround || g.airSeconds < coyoteTime && g.vy >= 0) {
		p.jumpBuffer = 0
		g.vy = JumpVelocity
		g.onGround = false
		g.airSeconds = coyoteTime // no second coyote jump
		g.squash = -0.12
		events.Jumped = true
		if math.Abs(p.alon.x-g.x) < 320 && p.alon.onGround {
			p.alon.jumpDelay = 0.12
		}
	} else if jumpPressed && !g.climbing && !g.onGround && !g.doubleUsed && g.airSeconds > 0.06 {
		// A second jump in mid-air, with a flip.
		p.jumpBuffer = 0
		g.vy = DoubleJumpVelocity
		g.doubleUsed = true
		g.spin = 0
		g.squash = -0.14
		events.DoubleJumped = true
		if !p.alon.onGround && !p.alon.leaping && math.Abs(p.alon.x-g.x) < 320 {
			p.alon.doubleDelay = 0.12
		}
	}
	if !g.climbing {
		wasAir := !g.onGround
		fallSpeed := g.vy
		p.updateVertical(g, currentLevel, frame, delta, &events, true)
		if wasAir && g.onGround && g.vy == 0 {
			if fallSpeed > 250 {
				events.Landed = true
				events.LandX, events.LandY = g.x, g.y
				events.LandSpeed = fallSpeed
				g.squash = min(0.26, fallSpeed/4000)
			}
		}
	}
	g.advanceSpin(delta)
	targetLean := 0.0
	if !g.climbing {
		targetLean = 0.06 * g.vx / gaiaMoveSpeed
		if !g.onGround {
			targetLean *= 0.6
		}
	}
	g.lean += (targetLean - g.lean) * min(1, 12*delta)
	if g.onGround && gaiaMoving && !g.climbing {
		p.stepIn -= delta
		if p.stepIn <= 0 {
			p.stepIn = stepSeconds
			events.Stepped = true
		}
	} else {
		p.stepIn = 0.05
	}

	switch {
	case g.climbing:
		g.setAnimation(p.climbAnimation("gaia", ladder))
		if in.Up || in.Down || move != 0 {
			g.animSeconds += delta
		}
	case !g.onGround:
		g.setAnimation("jump")
		g.animSeconds += delta
	case gaiaMoving:
		g.setAnimation("run")
		g.animSeconds += delta
	default:
		g.setAnimation("idle")
		g.animSeconds += delta
	}
	g.squash *= math.Exp(-10 * delta)

	p.updateAlon(delta, gaiaMoving, currentLevel, frame, &events)
	return events
}

// accelerate eases a run speed toward target: quick on the ground (and
// quicker still to stop or turn), a little floatier in the air.
func accelerate(v, target float64, onGround bool, delta float64) float64 {
	rate := airAccel
	if onGround {
		rate = groundAccel
		if target == 0 || target*v < 0 {
			rate = groundBrake
		}
	}
	step := rate * delta
	if math.Abs(target-v) <= step {
		return target
	}
	return v + math.Copysign(step, target-v)
}

// advanceSpin runs the double jump's flip; landing or climbing ends it.
func (a *actor) advanceSpin(delta float64) {
	if a.spin < 0 {
		return
	}
	a.spin += delta
	if a.spin >= spinSeconds || a.onGround || a.climbing {
		a.spin = -1
	}
}

// climbAnimation picks the climb for what is being climbed: facing a
// ladder from behind when that animation exists, side-on for a wall.
func (p *Players) climbAnimation(character string, zone ladderZone) string {
	if zone.ladder {
		if _, ok := p.catalog.Animation(character, ladderClimb); ok {
			return ladderClimb
		}
	}
	return "climb"
}

// climb moves Gaia on a ladder: up/down climbs, reaching the top steps
// off onto it, jumping or walking sideways lets go.
func (p *Players) climb(g *actor, in Input, ladder ladderZone, onLadder bool, move, delta float64, currentLevel *level.Level, frame level.Frame) {
	if !onLadder {
		g.climbing = false
		return
	}
	if p.jumpBuffer > 0 {
		p.jumpBuffer = 0
		g.climbing = false
		g.vy = JumpVelocity * 0.85
		return
	}
	center := (ladder.left + ladder.right) / 2
	g.x += (center - g.x) * min(1, 10*delta)
	if move != 0 && !in.Up && !in.Down {
		g.climbing = false
		g.vy = 0
		g.vx = move * gaiaMoveSpeed * 0.6
		g.x += g.vx * delta
		return
	}
	if in.Up {
		g.y -= climbSpeed * delta
		if g.y <= ladder.top {
			g.y = ladder.top
			g.climbing = false
			g.onGround = true
			g.vy = 0
		}
	}
	if in.Down {
		g.y += climbSpeed * delta
		if ground := p.surfaceBelow(g.x, g.y-1, currentLevel, frame); g.y >= ground {
			g.y = ground
			g.climbing = false
			g.onGround = true
		}
	}
}

func (p *Players) updateAlon(delta float64, gaiaMoving bool, currentLevel *level.Level, frame level.Frame, events *Events) {
	g, a := &p.gaia, &p.alon
	direction := 1.0
	if g.facingLeft {
		direction = -1
	}
	targetX := g.x - direction*followDistance
	distance := targetX - a.x

	// Gaia is somewhere Alon can't walk to (a platform, a ladder top): after
	// a moment he leaps to her. He also leaps when he falls far behind.
	gaiaSettled := g.onGround && !g.climbing
	if a.onGround && gaiaSettled && (g.y < a.y-40 || g.y > a.y+40) && math.Abs(g.x-a.x) < 420 {
		a.stuckSeconds += delta
	} else {
		a.stuckSeconds = 0
	}
	if a.onGround && (a.stuckSeconds > 0.35 || math.Abs(distance) > 520 && gaiaSettled) {
		// Land just behind Gaia, but on whatever she stands on, so he never
		// aims past a platform's edge and drops back down.
		tx := g.x - direction*30
		if s, ok := p.standingOn(g, frame); ok {
			if s.right-s.left > 24 {
				tx = min(max(tx, s.left+12), s.right-12)
			} else {
				tx = (s.left + s.right) / 2
			}
		}
		p.leap(a, tx, g.y)
	}
	if a.jumpDelay > 0 {
		a.jumpDelay -= delta
		if a.jumpDelay <= 0 && a.onGround {
			a.vy = JumpVelocity * 0.95
			a.onGround = false
			a.squash = -0.12
		}
	}
	if a.doubleDelay > 0 {
		a.doubleDelay -= delta
		if a.doubleDelay <= 0 && !a.onGround && !a.leaping {
			a.vy = DoubleJumpVelocity * 0.95
			a.spin = 0
			a.squash = -0.12
		}
	}

	// On a platform with Gaia, Alon stays on it instead of walking off.
	if a.onGround && math.Abs(a.y-g.y) < 2 {
		if s, ok := p.standingOn(a, frame); ok {
			targetX = min(max(targetX, s.left+12), s.right-12)
			distance = targetX - a.x
		}
	}
	following := math.Abs(distance) > 8
	previousAlonX := a.x
	if a.leaping {
		a.x += a.vx * delta
		a.facingLeft = a.vx < 0
	} else if following {
		a.x += math.Copysign(min(math.Abs(distance), alonMoveSpeed*delta), distance)
		a.facingLeft = distance < 0
	} else {
		a.facingLeft = g.facingLeft
	}
	a.x = min(max(a.x, 20), float64(currentLevel.Width)-20)
	wasAir := !a.onGround
	fallSpeed := a.vy
	p.updateVertical(a, currentLevel, frame, delta, events, false)
	if a.onGround {
		a.leaping = false
		if wasAir && fallSpeed > 250 {
			a.squash = min(0.22, fallSpeed/4500)
		}
	}
	a.advanceSpin(delta)
	a.lean += (0.05*math.Max(-1, math.Min(1, (a.x-previousAlonX)/(alonMoveSpeed*delta))) - a.lean) * min(1, 10*delta)
	switch {
	case !a.onGround:
		a.setAnimation("jump")
	case following || gaiaMoving:
		a.setAnimation("follow")
	default:
		a.setAnimation("idle")
	}
	a.animSeconds += delta
	a.squash *= math.Exp(-10 * delta)
}

// leap launches a on an arc that lands at (tx, ty), peaking above both ends.
func (p *Players) leap(a *actor, tx, ty float64) {
	apex := min(a.y, ty) - 90
	up := math.Sqrt(2 * Gravity * (a.y - apex))
	t := up/Gravity + math.Sqrt(2*(ty-apex)/Gravity)
	a.vy = -up
	a.vx = (tx - a.x) / t
	a.onGround = false
	a.leaping = true
	a.stuckSeconds = 0
	a.squash = -0.12
}

type surface struct {
	left, right, top float64
	index            int
	bouncy           bool
	moving           bool
	catchTop         float64 // lowest the feet may have been last update to land
}

type placementEntry struct {
	index     int
	placement level.Placement
	sprite    assets.Sprite
	width     float64
	height    float64
}

type movingSurface struct {
	placementEntry
	surfaceIndex int
}

type ladderZone struct {
	left, right, top, bottom float64
	ladder                   bool // rungs (climbed facing them), not a wall
}

func (p *Players) preparePlacements(frame level.Frame) {
	// Level-frame placement slices are immutable and reused between updates.
	var placements *level.Placement
	if len(frame.Placements) > 0 {
		placements = &frame.Placements[0]
	}
	if p.placementIndexSet && p.indexedPlacements == placements && p.indexedCount == len(frame.Placements) {
		return
	}

	p.surfaceCache = p.surfaceCache[:0]
	p.movingSurfaces = p.movingSurfaces[:0]
	p.ladderPlacements = p.ladderPlacements[:0]
	for index, placement := range frame.Placements {
		if placement.Parallax > 0 {
			continue
		}
		sprite, exists := p.catalog.Sprite(placement.AssetID)
		if !exists {
			continue
		}
		bounds := sprite.Image.Bounds()
		entry := placementEntry{
			index: index, placement: placement, sprite: sprite,
			width: float64(bounds.Dx()), height: float64(bounds.Dy()),
		}
		if sprite.Solid || sprite.Climbable {
			s := p.surfaceFor(entry)
			surfaceIndex := len(p.surfaceCache)
			p.surfaceCache = append(p.surfaceCache, s)
			if placement.Moves() {
				p.movingSurfaces = append(p.movingSurfaces, movingSurface{placementEntry: entry, surfaceIndex: surfaceIndex})
			}
		}
		if sprite.Climbable {
			p.ladderPlacements = append(p.ladderPlacements, entry)
		}
	}
	p.indexedPlacements = placements
	p.indexedCount = len(frame.Placements)
	p.placementIndexSet = true
	p.surfaceCacheValid = false
}

func (p *Players) surfaceFor(entry placementEntry) surface {
	placement, sprite := entry.placement, entry.sprite
	dx, dy := placement.Offset(p.clock)
	_, lastDY := placement.Offset(p.lastClock)
	top := placement.Y + dy + sprite.SurfaceTop*placement.Scale
	return surface{
		left:  placement.X + dx + sprite.SurfaceLeft*placement.Scale,
		right: placement.X + dx + sprite.SurfaceRight*placement.Scale,
		top:   top, index: entry.index, bouncy: sprite.Bouncy, moving: placement.Moves(),
		// Rising platforms can catch feet that were above them last update.
		catchTop: max(top, placement.Y+lastDY+sprite.SurfaceTop*placement.Scale),
	}
}

// surfaces lists everything a character can stand on: solid props (at
// their visible walking surface) and the tops of ladders.
func (p *Players) surfaces(frame level.Frame) []surface {
	p.preparePlacements(frame)
	var placements *level.Placement
	if len(frame.Placements) > 0 {
		placements = &frame.Placements[0]
	}
	if p.surfaceCacheValid &&
		p.surfacePlacements == placements &&
		p.surfaceCount == len(frame.Placements) &&
		p.surfaceClock == p.clock &&
		p.surfaceLastClock == p.lastClock {
		return p.surfaceCache
	}

	for _, moving := range p.movingSurfaces {
		p.surfaceCache[moving.surfaceIndex] = p.surfaceFor(moving.placementEntry)
	}
	p.surfacePlacements = placements
	p.surfaceCount = len(frame.Placements)
	p.surfaceClock = p.clock
	p.surfaceLastClock = p.lastClock
	p.surfaceCacheValid = true
	return p.surfaceCache
}

func (p *Players) standingOn(a *actor, frame level.Frame) (surface, bool) {
	for _, s := range p.surfaces(frame) {
		if math.Abs(s.top-a.y) < 1 && a.x+footHalfWidth > s.left && a.x-footHalfWidth < s.right {
			return s, true
		}
	}
	return surface{}, false
}

func (p *Players) ladderAt(a *actor, frame level.Frame) (ladderZone, bool) {
	p.preparePlacements(frame)
	for _, entry := range p.ladderPlacements {
		placement, sprite := entry.placement, entry.sprite
		dx, dy := placement.Offset(p.clock)
		z := ladderZone{
			left:   placement.X + dx + 10*placement.Scale,
			right:  placement.X + dx + (entry.width-10)*placement.Scale,
			top:    placement.Y + dy + sprite.SurfaceTop*placement.Scale,
			bottom: placement.Y + dy + entry.height*placement.Scale,
			ladder: sprite.Ladder,
		}
		if a.x > z.left && a.x < z.right && a.y >= z.top-2 && a.y <= z.bottom+30 {
			return z, true
		}
	}
	return ladderZone{}, false
}

// SurfaceBelow returns the highest walkable height at or below y for
// something centred at x whose feet reach halfWidth to each side (the floor
// when there is nothing else).
func (p *Players) SurfaceBelow(x, y, halfWidth float64, currentLevel *level.Level, frame level.Frame) float64 {
	best := float64(currentLevel.Height) - GroundInset
	for _, s := range p.surfaces(frame) {
		if x+halfWidth > s.left && x-halfWidth < s.right && s.top >= y && s.top < best {
			best = s.top
		}
	}
	return best
}

func (p *Players) surfaceBelow(x, y float64, currentLevel *level.Level, frame level.Frame) float64 {
	return p.SurfaceBelow(x, y, footHalfWidth, currentLevel, frame)
}

func (p *Players) updateVertical(a *actor, currentLevel *level.Level, frame level.Frame, delta float64, events *Events, isGaia bool) {
	previousY := a.y
	if a.onGround {
		// Still standing on something? Re-check so walking off an edge falls.
		a.y += 1
	} else {
		a.vy += Gravity * delta
		a.y += a.vy * delta
		a.airSeconds += delta
	}

	landingY := float64(currentLevel.Height) - GroundInset
	landed := a.vy >= 0 && previousY <= landingY && a.y >= landingY
	var landedOn *surface
	surfaces := p.surfaces(frame)
	for i := range surfaces {
		s := &surfaces[i]
		if a.x+footHalfWidth > s.left && a.x-footHalfWidth < s.right && a.vy >= 0 &&
			previousY <= s.catchTop && a.y >= s.top && (!landed || s.top < landingY) {
			landingY = s.top
			landed = true
			landedOn = s
		}
	}
	if !landed {
		if a.onGround {
			a.y = previousY
			a.onGround = false
			a.airSeconds = 0
			a.vy = 0
			a.ride = 0
		}
		return
	}
	a.y = landingY
	a.ride = 0
	if landedOn != nil && landedOn.moving {
		a.ride = landedOn.index + 1
	}
	if landedOn != nil && landedOn.bouncy && !a.onGround {
		a.vy = BounceVelocity
		a.onGround = false
		a.leaping = false
		a.squash = -0.18
		a.airSeconds = coyoteTime
		a.doubleUsed = false
		a.ride = 0
		if events != nil {
			events.Bounces = append(events.Bounces, Bounce{Index: landedOn.index, X: a.x, Y: landingY, Gaia: isGaia})
		}
		return
	}
	a.vy = 0
	a.onGround = true
	a.airSeconds = 0
	a.doubleUsed = false
}

func (p *Players) Draw(screen *ebiten.Image, view camera.Camera, currentLevel *level.Level, frame level.Frame) {
	for _, a := range []*actor{&p.alon, &p.gaia} {
		p.drawShadow(screen, a, view, currentLevel, frame)
	}
	p.drawActor(screen, p.alon, "alon", view)
	p.drawActor(screen, p.gaia, "gaia", view)
}

// GaiaFeet returns the point where Gaia stands.
func (p *Players) GaiaFeet() (float64, float64) {
	return p.gaia.x, p.gaia.y
}

// GaiaAirborne reports whether Gaia is in the air (jumping or falling).
func (p *Players) GaiaAirborne() bool {
	return !p.gaia.onGround && !p.gaia.climbing
}

func (p *Players) GaiaPosition() (float64, float64) {
	return p.gaia.x, p.gaia.y - 64
}

// GaiaVelocity is Gaia's speed (pixels per second; negative vy is rising).
func (p *Players) GaiaVelocity() (float64, float64) { return p.gaia.vx, p.gaia.vy }

// GaiaFacingLeft reports Gaia's facing, for the camera look-ahead.
func (p *Players) GaiaFacingLeft() bool { return p.gaia.facingLeft }

func (p *Players) drawShadow(screen *ebiten.Image, a *actor, view camera.Camera, currentLevel *level.Level, frame level.Frame) {
	if a.climbing {
		return
	}
	ground := p.surfaceBelow(a.x, a.y-1, currentLevel, frame)
	height := max(0, ground-a.y)
	fade := max(0, 1-height/260)
	if fade <= 0 {
		return
	}
	w := 70.0 * (0.6 + 0.4*fade)
	sx, sy := view.WorldToScreen(a.x, ground)
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	b := p.shadow.Bounds()
	o.GeoM.Scale(w/float64(b.Dx()), w*0.22/float64(b.Dy()))
	o.GeoM.Translate(sx-w/2, sy-w*0.13)
	o.ColorScale.ScaleAlpha(float32(0.45 * fade))
	screen.DrawImage(p.shadow, o)
}

func (p *Players) drawActor(screen *ebiten.Image, a actor, character string, view camera.Camera) {
	animation, ok := p.catalog.Animation(character, a.animation)
	if !ok || len(animation.Frames) == 0 {
		return
	}
	index := animationFrameIndex(a, animation)
	sprite := animation.Frames[index]
	scale := spriteScale
	if a.animation == "climb" {
		scale *= climbScale
	}
	bottom := float64(sprite.Bounds().Dy())
	if index < len(animation.Bottoms) && animation.Bottoms[index] > 0 {
		bottom = animation.Bottoms[index]
	}
	sx := scale * (1 + a.squash)
	sy := scale * (1 - a.squash)
	width := float64(sprite.Bounds().Dx())
	screenX, screenY := view.WorldToScreen(a.x, a.y)
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	// Origin at the feet (frame centre, lowest opaque row), then scale & place.
	options.GeoM.Translate(-width/2, -bottom)
	if a.facingLeft {
		options.GeoM.Scale(-sx, sy)
	} else {
		options.GeoM.Scale(sx, sy)
	}
	// Lean into the run, pivoting on the feet.
	options.GeoM.Rotate(a.lean)
	if a.spin >= 0 {
		// The double jump's flip, around the middle of the body.
		t := a.spin / spinSeconds
		turn := 2 * math.Pi * (1 - (1-t)*(1-t)*(1-t))
		if a.facingLeft {
			turn = -turn
		}
		pivot := BodyHeight / 2
		options.GeoM.Translate(0, pivot)
		options.GeoM.Rotate(turn)
		options.GeoM.Translate(0, -pivot)
	}
	options.GeoM.Translate(screenX, screenY+1)
	screen.DrawImage(sprite, options)
}

// animationFrameIndex picks the frame to show. Loops cycle; the jump is
// driven by vertical speed (take-off, rise, apex, fall) so the pose always
// matches the motion instead of crouching or standing in mid-air.
func animationFrameIndex(a actor, animation assets.Animation) int {
	n := len(animation.Frames)
	frameRate := float64(animation.FrameRate)
	if frameRate <= 0 {
		frameRate = animationFPS
	}
	if a.animation == "jump" && n >= 16 {
		t := (a.vy - JumpVelocity) / (-2 * JumpVelocity)
		t = min(max(t, 0), 1)
		return 5 + int(math.Round(t*6))
	}
	if a.animation == "climb" || a.animation == ladderClimb {
		frameRate = 18
	}
	return int(a.animSeconds*frameRate) % n
}

func shadowImage() *ebiten.Image {
	const size = 64
	img := ebiten.NewImage(size, size)
	pix := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := (float64(x) + 0.5 - size/2) / (size / 2)
			dy := (float64(y) + 0.5 - size/2) / (size / 2)
			a := max(0, 1-math.Sqrt(dx*dx+dy*dy))
			a = a * a * (3 - 2*a)
			v := byte(a * 255)
			i := (y*size + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 0, 0, 0, v
		}
	}
	img.WritePixels(pix)
	return img
}
