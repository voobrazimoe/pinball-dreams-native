package engine

// switchHeadphones is the H key: the softer stereo on or off, saved in
// settings.ini like HEADPHONES in the options.
func (c *Core) switchHeadphones() {
	c.headphones.On = !c.headphones.On
	text := "HEADPHONES OFF"
	if c.headphones.On {
		text = "HEADPHONES ON"
	}
	if c.headphones.Save() != nil {
		text = "COULD NOT SAVE"
	}
	c.notice.Show(text, c.now)
}
