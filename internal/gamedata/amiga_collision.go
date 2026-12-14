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
	zones := &t.Records.Zones.Floor
	if ramps {
		zones = t.Records.Zones.Ramps
	}
	if zones == nil {
		return nil, fmt.Errorf("missing Amiga collision layer")
	}
	writes := make([]*media.DreamsCollisionWrite, 0, len(events))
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
		writes = append(writes, write)
	}
	return t.withCollisionWrites(ramps, writes)
}

// WithCollisionTargetsReset applies target reset writes in the selected
// layer's group and target order. It returns a view of the resulting table.
func (t *AmigaTable) WithCollisionTargetsReset(ramps bool) (*AmigaTable, error) {
	if t.Records.Zones == nil {
		return nil, fmt.Errorf("collision target resets require a new export with pdimport -amiga-media")
	}
	zones := &t.Records.Zones.Floor
	if ramps {
		zones = t.Records.Zones.Ramps
	}
	if zones == nil {
		return nil, fmt.Errorf("missing Amiga collision layer")
	}
	var writes []*media.DreamsCollisionWrite
	for _, group := range zones.Targets {
		for _, target := range group.Targets {
			if target.CollisionReset != nil {
				writes = append(writes, target.CollisionReset)
			}
		}
	}
	return t.withCollisionWrites(ramps, writes)
}

func (t *AmigaTable) withCollisionWrites(ramps bool, writes []*media.DreamsCollisionWrite) (*AmigaTable, error) {
	layer := t.Floor
	if ramps {
		layer = t.Ramps
	}
	if layer == nil || layer.planes != amigaCollisionPlanes {
		return nil, fmt.Errorf("missing Amiga collision layer")
	}
	if len(writes) == 0 {
		return t, nil
	}
	result := *t
	collision := *layer
	collision.data = bytes.Clone(layer.data)
	for _, write := range writes {
		if err := write.Apply(collision.data); err != nil {
			return nil, err
		}
	}
	if ramps {
		result.Ramps = &collision
	} else {
		result.Floor = &collision
	}
	return &result, nil
}
