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
	spriteScale    = 0.68
	climbScale     = 0.8 // climb frames are drawn larger inside their 256px cells
	gaiaMoveSpeed  = 280.0
	alonMoveSpeed  = 340.0
	JumpVelocity   = -640.0
	BounceVelocity = -1020.0
	Gravity        = 1500.0
	MoveSpeed      = gaiaMoveSpeed
	climbSpeed     = 210.0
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
	Landed       bool
	LandX, LandY float64
	Bounces      []Bounce
}

type Players struct {
	catalog    *assets.Catalog
	gaia       actor
	alon       actor
	jumpBuffer float64
	shadow     *ebiten.Image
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
	p.gaia = actor{x: gaiaX, y: p.surfaceBelow(gaiaX, 0, currentLevel, frame), onGround: true, animation: "idle"}
	p.alon = actor{x: alonX, y: p.surfaceBelow(alonX, 0, currentLevel, frame), onGround: true, animation: "idle"}
	p.jumpBuffer = 0
}

// Teleport drops both characters at x (Gaia) and just behind her (Alon),
// falling from y. Used by the screenshot tool.
func (p *Players) Teleport(x, y float64) {
	p.gaia = actor{x: x, y: y, animation: "idle"}
	p.alon = actor{x: x - followDistance, y: y, animation: "idle"}
}

// Idle keeps both characters standing (used while the celebration plays);
// they still finish any fall so nobody freezes in mid-air.
func (p *Players) Idle(delta float64, currentLevel *level.Level, frame level.Frame) {
	for _, a := range []*actor{&p.gaia, &p.alon} {
		a.vx = 0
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
	if in.Jump || in.UpPressed && !onLadder {
		p.jumpBuffer = jumpBufferTime
	} else {
		p.jumpBuffer = max(0, p.jumpBuffer-delta)
	}
	if !g.climbing && onLadder && (in.Up && g.y > ladder.top+4 || in.Down && g.onGround && math.Abs(g.y-ladder.top) < 2) {
		g.climbing = true
		g.onGround = false
		g.vy = 0
	}

	previousX := g.x
	if g.climbing {
		p.climb(g, in, ladder, onLadder, move, delta, currentLevel, frame)
	} else {
		g.x += move * gaiaMoveSpeed * delta
	}
	g.x = min(max(g.x, 20), float64(currentLevel.Width)-20)
	gaiaMoving := math.Abs(g.x-previousX) > 0.01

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
	}
	if !g.climbing {
		wasAir := !g.onGround
		fallSpeed := g.vy
		p.updateVertical(g, currentLevel, frame, delta, &events, true)
		if wasAir && g.onGround && g.vy == 0 {
			if fallSpeed > 250 {
				events.Landed = true
				events.LandX, events.LandY = g.x, g.y
				g.squash = min(0.22, fallSpeed/4500)
			}
		}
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
		g.x += move * gaiaMoveSpeed * delta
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

	// On a platform with Gaia, Alon stays on it instead of walking off.
	if a.onGround && math.Abs(a.y-g.y) < 2 {
		if s, ok := p.standingOn(a, frame); ok {
			targetX = min(max(targetX, s.left+12), s.right-12)
			distance = targetX - a.x
		}
	}
	following := math.Abs(distance) > 8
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
}

type ladderZone struct {
	left, right, top, bottom float64
	ladder                   bool // rungs (climbed facing them), not a wall
}

// surfaces lists everything a character can stand on: solid props (at
// their visible walking surface) and the tops of ladders.
func (p *Players) surfaces(frame level.Frame) []surface {
	var list []surface
	for index, placement := range frame.Placements {
		sprite, exists := p.catalog.Sprite(placement.AssetID)
		if !exists || placement.Parallax > 0 || !sprite.Solid && !sprite.Climbable {
			continue
		}
		s := surface{
			left:   placement.X + sprite.SurfaceLeft*placement.Scale,
			right:  placement.X + sprite.SurfaceRight*placement.Scale,
			top:    placement.Y + sprite.SurfaceTop*placement.Scale,
			index:  index,
			bouncy: sprite.Bouncy,
		}
		list = append(list, s)
	}
	return list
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
	for _, placement := range frame.Placements {
		sprite, exists := p.catalog.Sprite(placement.AssetID)
		if !exists || placement.Parallax > 0 || !sprite.Climbable {
			continue
		}
		b := sprite.Image.Bounds()
		z := ladderZone{
			left:   placement.X + 10*placement.Scale,
			right:  placement.X + float64(b.Dx()-10)*placement.Scale,
			top:    placement.Y + sprite.SurfaceTop*placement.Scale,
			bottom: placement.Y + float64(b.Dy())*placement.Scale,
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
			previousY <= s.top && a.y >= s.top && (!landed || s.top < landingY) {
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
		}
		return
	}
	a.y = landingY
	if landedOn != nil && landedOn.bouncy && !a.onGround {
		a.vy = BounceVelocity
		a.onGround = false
		a.leaping = false
		a.squash = -0.18
		a.airSeconds = coyoteTime
		if events != nil {
			events.Bounces = append(events.Bounces, Bounce{Index: landedOn.index, X: a.x, Y: landingY, Gaia: isGaia})
		}
		return
	}
	a.vy = 0
	a.onGround = true
	a.airSeconds = 0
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
