package player

import (
	"fmt"
	"math"

	"gaia.com/assets"
	"gaia.com/internal/camera"
	"gaia.com/internal/level"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	spriteScale        = 0.5
	gaiaMoveSpeed      = 250.0
	alonMoveSpeed      = 320.0
	jumpVelocity       = -520.0
	gravity            = 1250.0
	groundInset        = 22.0
	followDistance     = 88.0
	animationFrameRate = 10.0
)

type actor struct {
	x           float64
	y           float64
	velocityY   float64
	facingLeft  bool
	onGround    bool
	animation   string
	animSeconds float64
}

func (a *actor) setAnimation(animation string) {
	if a.animation == animation {
		return
	}
	a.animation = animation
	a.animSeconds = 0
}

type Players struct {
	catalog *assets.Catalog
	gaia    actor
	alon    actor
}

func New(catalog *assets.Catalog) (*Players, error) {
	for _, animation := range [][2]string{
		{"gaia", "idle"},
		{"gaia", "run"},
		{"gaia", "jump"},
		{"alon", "idle"},
		{"alon", "follow"},
	} {
		if _, ok := catalog.Animation(animation[0], animation[1]); !ok {
			return nil, fmt.Errorf("required player animation %s/%s is missing", animation[0], animation[1])
		}
	}
	return &Players{
		catalog: catalog,
		gaia:    actor{x: 220, y: level.DefaultHeight - groundInset, onGround: true, animation: "idle"},
		alon:    actor{x: 130, y: level.DefaultHeight - groundInset, onGround: true, animation: "idle"},
	}, nil
}

func (p *Players) Update(delta float64, currentLevel *level.Level, frame level.Frame) {
	if delta <= 0 {
		return
	}
	const maxDelta = 1.0 / 20
	delta = min(delta, maxDelta)
	move := 0.0
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		move--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		move++
	}
	previousGaiaX := p.gaia.x
	p.gaia.x += move * gaiaMoveSpeed * delta
	p.gaia.x = min(max(p.gaia.x, 0), float64(currentLevel.Width))
	gaiaMoving := p.gaia.x != previousGaiaX
	if move != 0 {
		p.gaia.facingLeft = move < 0
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && p.gaia.onGround ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && p.gaia.onGround ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) && p.gaia.onGround {
		p.gaia.velocityY = jumpVelocity
		p.gaia.onGround = false
	}
	p.updateVertical(&p.gaia, currentLevel, frame, delta)
	gaiaAnimation := "idle"
	if !p.gaia.onGround {
		gaiaAnimation = "jump"
	} else if gaiaMoving {
		gaiaAnimation = "run"
	}
	p.gaia.setAnimation(gaiaAnimation)
	p.gaia.animSeconds += delta

	direction := 1.0
	if p.gaia.facingLeft {
		direction = -1
	}
	targetX := p.gaia.x - direction*followDistance
	distance := targetX - p.alon.x
	following := math.Abs(distance) > 8
	if following {
		p.alon.x += math.Copysign(min(math.Abs(distance), alonMoveSpeed*delta), distance)
		p.alon.facingLeft = distance < 0
	}
	p.alon.setAnimation(followerAnimation(distance, gaiaMoving))
	p.alon.x = min(max(p.alon.x, 0), float64(currentLevel.Width))
	p.updateVertical(&p.alon, currentLevel, frame, delta)
	p.alon.animSeconds += delta
}

func followerAnimation(distance float64, leaderMoving bool) string {
	if math.Abs(distance) > 8 || leaderMoving {
		return "follow"
	}
	return "idle"
}

func (p *Players) updateVertical(actor *actor, currentLevel *level.Level, frame level.Frame, delta float64) {
	previousY := actor.y
	if !actor.onGround {
		actor.velocityY += gravity * delta
		actor.y += actor.velocityY * delta
	}

	landingY := float64(currentLevel.Height) - groundInset
	landed := actor.velocityY >= 0 && previousY <= landingY && actor.y >= landingY
	for _, placement := range frame.Placements {
		sprite, exists := p.catalog.Sprite(placement.AssetID)
		if !exists || !sprite.Solid {
			continue
		}
		left := placement.X
		right := left + float64(sprite.Image.Bounds().Dx())*placement.Scale
		actorLeft := actor.x - 42
		actorRight := actor.x + 42
		top := placement.Y
		if actorRight > left && actorLeft < right && actor.velocityY >= 0 &&
			previousY <= top && actor.y >= top && (!landed || top < landingY) {
			landingY = top
			landed = true
		}
	}
	if landed {
		actor.y = landingY
		actor.velocityY = 0
		actor.onGround = true
		return
	}
	actor.onGround = false
}

func (p *Players) Draw(screen *ebiten.Image, view camera.Camera) {
	p.drawActor(screen, p.alon, "alon", view)
	p.drawActor(screen, p.gaia, "gaia", view)
}

func (p *Players) GaiaPosition() (float64, float64) {
	return p.gaia.x, p.gaia.y - 64
}

func (p *Players) drawActor(screen *ebiten.Image, actor actor, character string, view camera.Camera) {
	animation, ok := p.catalog.Animation(character, actor.animation)
	if !ok || len(animation.Frames) == 0 {
		return
	}
	sprite := animation.Frames[animationFrameIndex(actor, animation)]
	width := float64(sprite.Bounds().Dx()) * spriteScale
	height := float64(sprite.Bounds().Dy()) * spriteScale
	screenX, screenY := view.WorldToScreen(actor.x-width/2, actor.y-height)
	options := &ebiten.DrawImageOptions{}
	if actor.facingLeft {
		options.GeoM.Scale(-spriteScale, spriteScale)
		options.GeoM.Translate(screenX+width, screenY)
	} else {
		options.GeoM.Scale(spriteScale, spriteScale)
		options.GeoM.Translate(screenX, screenY)
	}
	screen.DrawImage(sprite, options)
}

func animationFrameIndex(actor actor, animation assets.Animation) int {
	frameRate := animation.FrameRate
	if frameRate <= 0 {
		frameRate = int(animationFrameRate)
	}
	frame := int(actor.animSeconds * float64(frameRate))
	if actor.animation == "jump" {
		frame = min(frame, len(animation.Frames)-1)
	} else {
		frame %= len(animation.Frames)
	}
	return frame
}
