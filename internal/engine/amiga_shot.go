package engine

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"

	"pinballdreams/internal/gamedata"
)

const (
	shotCenterOffset = 8
	shotGravity      = 0.15625 // pixels per frame squared
	shotSpringGain   = 0.32    // pixels per frame per held tick
	shotMaxSpeed     = 16.0
	shotRestitution  = 0.55
)

type shotVector struct{ x, y float64 }

type amigaShotPhase string

const (
	shotServing   amigaShotPhase = "serving"
	shotReady     amigaShotPhase = "ready"
	shotLaunching amigaShotPhase = "launching"
)

// AmigaShot is a headless native serve and launch diagnostic. It uses a
// swept disk, constant gravity and the imported floor. Each Step is one
// 50 Hz frame and takes the level of the spring input.
type AmigaShot struct {
	table     *gamedata.AmigaTable
	center    shotVector
	speed     shotVector
	radius    float64
	phase     amigaShotPhase
	pull      int
	frame     int
	lastZones map[int]bool
}

type AmigaShotContact struct {
	X    int   `json:"x"`
	Y    int   `json:"y"`
	Kind uint8 `json:"kind"`
}

// AmigaShotFrame reports native positions as sprite origins, velocities
// in pixels per frame and the first collision encountered on this frame.
type AmigaShotFrame struct {
	Frame    int               `json:"frame"`
	Phase    amigaShotPhase    `json:"phase"`
	Position [2]float64        `json:"position"`
	Velocity [2]float64        `json:"velocity"`
	Contact  *AmigaShotContact `json:"contact,omitempty"`
	Events   []int             `json:"events,omitempty"`
}

// NewAmigaShot serves a ball at the imported sprite origin.
func NewAmigaShot(table *gamedata.AmigaTable) (*AmigaShot, error) {
	if table.Floor == nil || table.Records.Serve == nil || table.Records.Zones == nil {
		return nil, fmt.Errorf("serve, zones and floor require a current pdimport -amiga-media export")
	}
	var mask uint16
	for at := 0; at+2 <= len(table.BallSprite); at += 2 {
		mask |= binary.BigEndian.Uint16(table.BallSprite[at:])
	}
	if mask == 0 {
		return nil, fmt.Errorf("imported ball sprite has no visible pixels")
	}
	serve := table.Records.Serve
	shot := &AmigaShot{
		table:  table,
		center: shotVector{float64(serve.X + shotCenterOffset), float64(serve.Y + shotCenterOffset)},
		radius: float64(16-bits.LeadingZeros16(mask)-bits.TrailingZeros16(mask)) / 2,
		phase:  shotServing,
	}
	if _, _, hit := shot.collision(shot.center); hit {
		return nil, fmt.Errorf("imported serve point (%d,%d) intersects the floor", serve.X, serve.Y)
	}
	return shot, nil
}

// Step advances one frame and returns the resulting motion and writes.
func (s *AmigaShot) Step(spring bool) (AmigaShotFrame, error) {
	frame := AmigaShotFrame{Frame: s.frame}
	s.frame++
	switch {
	case frame.Frame == 0:
		// Expose the serve origin before gravity seats the ball.
	case s.phase == shotReady:
		if spring {
			s.pull = min(s.pull+1, int(math.Ceil(shotMaxSpeed/shotSpringGain)))
		} else if s.pull > 0 {
			s.speed.y = -min(float64(s.pull)*shotSpringGain, shotMaxSpeed)
			s.phase = shotLaunching
		}
	default:
		frame.Contact = s.move()
		if s.phase == shotLaunching {
			var err error
			frame.Events, err = s.updateZones()
			if err != nil {
				return AmigaShotFrame{}, err
			}
		}
	}
	frame.Phase = s.phase
	frame.Position = [2]float64{s.center.x - shotCenterOffset, s.center.y - shotCenterOffset}
	frame.Velocity = [2]float64{s.speed.x, s.speed.y}
	return frame, nil
}

func (s *AmigaShot) move() *AmigaShotContact {
	s.speed.y += shotGravity
	steps := max(1, int(math.Ceil(2*math.Hypot(s.speed.x, s.speed.y))))
	var first *AmigaShotContact
	for range steps {
		next := shotVector{s.center.x + s.speed.x/float64(steps), s.center.y + s.speed.y/float64(steps)}
		contact, normal, hit := s.collision(next)
		if !hit {
			s.center = next
			continue
		}
		if s.phase == shotServing {
			s.phase = shotReady
			s.speed = shotVector{}
			return &contact
		}
		if first == nil {
			first = &contact
		}
		length := math.Hypot(normal.x, normal.y)
		if length == 0 {
			s.speed = shotVector{}
			break
		}
		nx, ny := normal.x/length, normal.y/length
		if inward := s.speed.x*nx + s.speed.y*ny; inward < 0 {
			s.speed.x -= (1 + shotRestitution) * inward * nx
			s.speed.y -= (1 + shotRestitution) * inward * ny
		}
	}
	return first
}

func (s *AmigaShot) collision(center shotVector) (AmigaShotContact, shotVector, bool) {
	var contact AmigaShotContact
	var normal shotVector
	bounds := s.table.Floor.Bounds()
	for y := int(math.Floor(center.y - s.radius)); y <= int(math.Floor(center.y+s.radius)); y++ {
		for x := int(math.Floor(center.x - s.radius)); x <= int(math.Floor(center.x+s.radius)); x++ {
			dx, dy := center.x-float64(x)-0.5, center.y-float64(y)-0.5
			if dx*dx+dy*dy >= s.radius*s.radius {
				continue
			}
			kind := s.table.Floor.At(x, y)
			if x < bounds.Min.X || y < bounds.Min.Y || x >= bounds.Max.X || y >= bounds.Max.Y {
				kind = 7
			}
			if kind != 0 {
				if contact.Kind == 0 {
					contact = AmigaShotContact{X: x, Y: y, Kind: kind}
				}
				normal.x += dx
				normal.y += dy
			}
		}
	}
	return contact, normal, contact.Kind != 0
}

func (s *AmigaShot) updateZones() ([]int, error) {
	nextZones := make(map[int]bool)
	var events []int
	x, y := int(math.Floor(s.center.x)), int(math.Floor(s.center.y))
	for _, zone := range s.table.Records.Zones.Floor.Events {
		if zone.Collision == nil || x < zone.Left || x > zone.Right || y < zone.Top || y > zone.Bottom {
			continue
		}
		if !s.lastZones[zone.Event] && !nextZones[zone.Event] {
			events = append(events, zone.Event)
		}
		nextZones[zone.Event] = true
	}
	if len(events) != 0 {
		next, err := s.table.WithCollisionEvents(false, events)
		if err != nil {
			return nil, err
		}
		s.table = next
	}
	s.lastZones = nextZones
	return events, nil
}
