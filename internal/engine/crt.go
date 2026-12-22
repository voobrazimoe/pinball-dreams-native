package engine

import "pinballdreams/internal/options"

func (c *Core) SetCRTSupport(ok bool) { c.crt.Supported = ok }

// displayCRT is the saved profile where the host draws CRT, else off.
func (c *Core) displayCRT() uint32 {
	if !c.crt.Supported {
		return 0
	}
	return c.crt.Profile
}

// cycleCRT is the S key: the next CRT profile, saved in settings.ini.
func (c *Core) cycleCRT() {
	next := (c.crt.Profile + 1) % uint32(len(options.CRTNames))
	if err := c.crt.Save(next); err != nil {
		c.notice.Show("COULD NOT SAVE CRT", c.now)
	} else {
		c.notice.Show("CRT "+options.CRTNames[next], c.now)
	}
}
