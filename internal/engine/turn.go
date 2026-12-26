package engine

import "github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

// ROTATE in the options is for a monitor on its side while the desktop stays
// wide; the host turns the picture.

var _ hostabi.Turner = (*Core)(nil)

func (c *Core) SetTurnSupport(ok bool) { c.turn.Supported = ok }

func (c *Core) Turn() hostabi.Turn {
	if !c.turn.Supported {
		return hostabi.TurnNone
	}
	return c.turn.Turn
}

func (c *Core) SetTurn(turn hostabi.Turn) {
	c.turn.Turn = turn
	if err := c.turn.Save(); err != nil {
		c.notice.Show("COULD NOT SAVE", c.now)
	}
}

// turned brings the whole table with a turned picture, which is tall enough
// for it, and the earlier view back without.
func (c *Core) turned(before, after hostabi.Turn) {
	whole := c.wholeTable
	switch {
	case before == hostabi.TurnNone:
		c.scrolls = !whole
		whole = true
	case after == hostabi.TurnNone && c.scrolls:
		whole = false
	}
	if whole != c.wholeTable {
		if err := c.setView(whole); err != nil {
			c.notice.Show("COULD NOT SAVE", c.now)
		}
	}
}
