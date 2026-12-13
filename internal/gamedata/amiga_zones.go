package gamedata

import (
	"fmt"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

func validateAmigaZones(records AmigaTableRecords, hasRamps bool) error {
	zones := records.Zones
	if (zones.Ramps != nil) != hasRamps {
		return fmt.Errorf("zone layers do not match the collision layers")
	}
	inside := func(b media.DreamsZoneBounds) bool {
		return b.Left >= 0 && b.Top >= 0 && b.Left <= b.Right && b.Top <= b.Bottom &&
			b.Right <= PlayfieldWidth && b.Bottom <= PlayfieldHeight
	}
	validLamp := func(l *media.DreamsLampRef) bool {
		return l == nil || l.Group >= 0 && l.Group < len(records.LampGroups) &&
			l.Lamp >= 0 && l.Lamp < len(records.LampGroups[l.Group])
	}
	for _, layer := range []*media.DreamsZoneLayer{&zones.Floor, zones.Ramps} {
		if layer == nil {
			continue
		}
		for _, event := range layer.Events {
			if !inside(event.DreamsZoneBounds) || !validLamp(event.Lamp) || event.Event < 0 {
				return fmt.Errorf("invalid event zone at (%d,%d)", event.Left, event.Top)
			}
			switch event.Probe {
			case "ball", "sprite", "contact-3", "contact-7":
			default:
				return fmt.Errorf("unknown event zone probe %q", event.Probe)
			}
		}
		for _, group := range layer.Targets {
			if !inside(group.DreamsZoneBounds) {
				return fmt.Errorf("invalid target group at (%d,%d)", group.Left, group.Top)
			}
			for _, target := range group.Targets {
				if !inside(target.DreamsZoneBounds) || !validLamp(target.Lamp) {
					return fmt.Errorf("invalid target at (%d,%d)", target.Left, target.Top)
				}
			}
		}
	}
	return nil
}
