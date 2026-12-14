package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"

	"pinballdreams/internal/gamedata"
)

func amigaView(root string, number int, overlay string, pose int, events []int) (image.Image, error) {
	table, err := gamedata.LoadAmigaTable(root, number)
	if err != nil {
		return nil, err
	}
	if len(events) != 0 {
		if overlay != "floor" && overlay != "floor-with-flippers" && overlay != "ramps" {
			return nil, fmt.Errorf("-collision-events requires a floor or ramps overlay")
		}
		table, err = table.WithCollisionEvents(overlay == "ramps", events)
		if err != nil {
			return nil, err
		}
	}
	switch overlay {
	case "":
		return table.Playfield, nil
	case "floor":
		return overlayPlanes(table.Playfield, table.Floor), nil
	case "floor-with-flippers":
		floor, err := table.FloorWithFlippers(pose, pose)
		if err != nil {
			return nil, err
		}
		return overlayPlanes(table.Playfield, floor), nil
	case "ramps":
		if table.Ramps == nil {
			return nil, fmt.Errorf("this table has no ramp collision layer")
		}
		return overlayPlanes(table.Playfield, table.Ramps), nil
	case "occlusion":
		return overlayPlanes(table.Playfield, table.BallOcclusion), nil
	case "ramp-occlusion":
		if table.Ramps == nil {
			return nil, fmt.Errorf("this table has no ramp layer")
		}
		if table.RampOcclusion == nil {
			return nil, fmt.Errorf("ramp occlusion requires a new export with pdimport -amiga-media")
		}
		return overlayPlanes(table.Playfield, table.RampOcclusion), nil
	case "switches":
		view := previewCanvas(table.Playfield, table.Playfield.Bounds())
		for _, zone := range table.Records.RampSwitches {
			c := color.RGBA{R: 255, G: 189, B: 38, A: 255}
			if zone.Ramp {
				c = color.RGBA{R: 38, G: 213, B: 255, A: 255}
			}
			paintOutline(view, image.Rect(zone.Left, zone.Top, zone.Right+1, zone.Bottom+1), c)
		}
		return view, nil
	case "lamps":
		return overlayLamps(table), nil
	case "zones", "ramp-zones":
		return overlayZones(table, overlay == "ramp-zones")
	case "flippers":
		view := previewCanvas(table.Playfield, table.Playfield.Bounds())
		ink := image.NewUniform(color.NRGBA{R: 255, G: 189, B: 38, A: 160})
		for side := range table.Records.Flippers {
			mask, err := table.FlipperMask(side, pose)
			if err != nil {
				return nil, err
			}
			draw.DrawMask(view, mask.Bounds(), ink, image.Point{}, mask, mask.Bounds().Min, draw.Over)
		}
		return view, nil
	default:
		return nil, fmt.Errorf("unknown Amiga overlay %q", overlay)
	}
}

func overlayZones(table *gamedata.AmigaTable, ramps bool) (*image.RGBA, error) {
	if table.Records.Zones == nil {
		return nil, fmt.Errorf("trigger zones require a new export with pdimport -amiga-media")
	}
	layer := &table.Records.Zones.Floor
	if ramps {
		layer = table.Records.Zones.Ramps
		if layer == nil {
			return nil, fmt.Errorf("this table has no ramp trigger zones")
		}
	}
	view := previewCanvas(table.Playfield, table.Playfield.Bounds())
	outline := func(b media.DreamsZoneBounds, end int, tint color.RGBA) {
		rect := image.Rect(b.Left, b.Top, b.Right+end, b.Bottom+end).Intersect(view.Bounds())
		if !rect.Empty() {
			paintOutline(view, rect, tint)
		}
	}
	for _, event := range layer.Events {
		end := 1
		tint := color.RGBA{R: 38, G: 213, B: 255, A: 255}
		switch event.Probe {
		case "sprite":
			tint = color.RGBA{R: 255, G: 222, B: 90, A: 255}
		case "contact-3":
			end = 0
			tint = color.RGBA{R: 255, G: 139, B: 55, A: 255}
		case "contact-7":
			end = 0
			tint = color.RGBA{R: 240, G: 129, B: 224, A: 255}
		}
		outline(event.DreamsZoneBounds, end, tint)
	}
	for _, group := range layer.Targets {
		outline(group.DreamsZoneBounds, 1, color.RGBA{R: 72, G: 204, B: 147, A: 255})
		for _, target := range group.Targets {
			outline(target.DreamsZoneBounds, 1, color.RGBA{R: 170, G: 251, B: 167, A: 255})
		}
	}
	return view, nil
}

func previewCanvas(bg image.Image, bounds image.Rectangle) *image.RGBA {
	out := image.NewRGBA(bounds)
	draw.Draw(out, bounds, image.NewUniform(color.RGBA{R: 24, G: 24, B: 24, A: 255}), image.Point{}, draw.Src)
	draw.Draw(out, bg.Bounds(), bg, bg.Bounds().Min, draw.Src)
	return out
}

func overlayPlanes(bg image.Image, bits *gamedata.AmigaBitplanes) *image.RGBA {
	view := previewCanvas(bg, bg.Bounds().Union(bits.Bounds()))
	colors := color.Palette{
		color.NRGBA{},
		color.NRGBA{R: 255, G: 126, B: 81, A: 168},
		color.NRGBA{R: 105, G: 213, B: 255, A: 168},
		color.NRGBA{R: 245, G: 225, B: 106, A: 168},
		color.NRGBA{R: 196, G: 150, B: 255, A: 168},
		color.NRGBA{R: 120, G: 243, B: 157, A: 168},
		color.NRGBA{R: 255, G: 144, B: 205, A: 168},
		color.NRGBA{R: 247, G: 245, B: 231, A: 168},
	}
	layer := image.NewPaletted(bits.Bounds(), colors)
	for y := range layer.Rect.Dy() {
		for x := range layer.Rect.Dx() {
			layer.SetColorIndex(x, y, bits.At(x, y))
		}
	}
	draw.Draw(view, layer.Bounds(), layer, layer.Bounds().Min, draw.Over)
	return view
}

func overlayLamps(table *gamedata.AmigaTable) *image.RGBA {
	view := previewCanvas(table.Playfield, table.Playfield.Bounds())
	mask := image.NewAlpha(view.Bounds())
	for _, group := range table.Records.LampGroups {
		for _, lamp := range group {
			stride := lamp.Width / 8
			for row := range lamp.Height {
				// The lamp blit masks out its last word. Leave it out
				// of the preview while retaining it in the source.
				for column := range lamp.Width - 16 {
					if lamp.Mask[row*stride+column/8]&(0x80>>(column%8)) != 0 {
						mask.SetAlpha(lamp.X+column, lamp.Y+row, color.Alpha{A: 255})
					}
				}
			}
		}
	}
	ink := image.NewUniform(color.NRGBA{R: 255, G: 221, B: 77, A: 160})
	draw.DrawMask(view, view.Bounds(), ink, image.Point{}, mask, mask.Bounds().Min, draw.Over)
	return view
}

func paintOutline(dst *image.RGBA, rect image.Rectangle, c color.Color) {
	for x := rect.Min.X; x < rect.Max.X; x++ {
		dst.Set(x, rect.Min.Y, c)
		dst.Set(x, rect.Max.Y-1, c)
	}
	for y := rect.Min.Y + 1; y < rect.Max.Y-1; y++ {
		dst.Set(rect.Min.X, y, c)
		dst.Set(rect.Max.X-1, y, c)
	}
}
