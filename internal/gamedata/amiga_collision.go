package gamedata

import (
	"bytes"
	"fmt"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

// WithCollisionEvents returns a table view with the given collision writes
// applied in order to the selected layer. The imported table and any earlier
// views may be reused. Event IDs refer to the selected layer's ball zones.
func (t *AmigaTable) WithCollisionEvents(ramps bool, events []int) (*AmigaTable, error) {
	if len(events) == 0 {
		return t, nil
	}
	if t.Records.Zones == nil {
		return nil, fmt.Errorf("collision events require a new export with pdimport -amiga-media")
	}
	zones, layer := &t.Records.Zones.Floor, t.Floor
	if ramps {
		zones, layer = t.Records.Zones.Ramps, t.Ramps
	}
	if zones == nil || layer == nil || layer.planes != amigaCollisionPlanes {
		return nil, fmt.Errorf("missing Amiga collision layer")
	}
	result := *t
	collision := *layer
	collision.data = bytes.Clone(layer.data)
	for _, id := range events {
		var write *media.DreamsCollisionWrite
		for _, zone := range zones.Events {
			if zone.Event == id && zone.Collision != nil {
				write = zone.Collision
				break
			}
		}
		if write == nil {
			return nil, fmt.Errorf("event %d has no collision write on this layer", id)
		}
		if err := write.Apply(collision.data); err != nil {
			return nil, fmt.Errorf("event %d: %w", id, err)
		}
	}
	if ramps {
		result.Ramps = &collision
	} else {
		result.Floor = &collision
	}
	return &result, nil
}
