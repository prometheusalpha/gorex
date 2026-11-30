package main

import (
	"bytes"
	"io"
)

// blinkOn is DEC mode 12, which the session server's snapshot sets: its
// terminal blinks by default, and settings.json's solid cursor, which only
// sets the default of the panes' terminals, would give way to it.
var blinkOn = []byte("\x1b[?12h")

// solidConn drops blinkOn from what a session sends, as the cursor
// setting "solid" asks. A program that sets it is dropped too.
type solidConn struct {
	io.ReadWriteCloser
	// Resize is passed on to the session, which the terminal tells its size.
	resize func(cols, rows int) error
	// held is the start of a blinkOn that a read ended in, kept for the next;
	// out is what is filtered and not yet read.
	held, out []byte
}

func (c *solidConn) Resize(cols, rows int) error { return c.resize(cols, rows) }

func (c *solidConn) Read(p []byte) (int, error) {
	for len(c.out) == 0 {
		n, err := c.ReadWriteCloser.Read(p)
		data := append(c.held, p[:n]...)
		c.held = nil
		data = bytes.ReplaceAll(data, blinkOn, nil)
		if err == nil {
			// Keep back what may be the start of blinkOn.
			for k := min(len(blinkOn)-1, len(data)); k > 0; k-- {
				if bytes.HasSuffix(data, blinkOn[:k]) {
					c.held = bytes.Clone(data[len(data)-k:])
					data = data[:len(data)-k]
					break
				}
			}
		}
		c.out = data
		if err != nil {
			m := copy(p, c.out)
			c.out = c.out[m:]
			if len(c.out) == 0 {
				return m, err
			}
			return m, nil
		}
	}
	m := copy(p, c.out)
	c.out = c.out[m:]
	return m, nil
}
