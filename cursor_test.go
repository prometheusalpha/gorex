package main

import (
	"io"
	"testing"
)

// chunks reads one chunk at a time, as a session's stream does.
type chunks struct {
	io.WriteCloser
	c []string
}

func (r *chunks) Read(p []byte) (int, error) {
	if len(r.c) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.c[0])
	r.c = r.c[1:]
	return n, nil
}

// TestSolidConn drops the blink mode wherever a read ends, and keeps
// what looks like it.
func TestSolidConn(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{[]string{"a\x1b[?12hb"}, "ab"},
		{[]string{"a\x1b[?1", "2hb"}, "ab"},
		{[]string{"a\x1b", "[", "?12", "hb"}, "ab"},
		{[]string{"\x1b[?12h", "ab"}, "ab"},
		{[]string{"x\x1b[?25h", "y\x1b[?"}, "x\x1b[?25hy\x1b[?"},
	} {
		got, err := io.ReadAll(&solidConn{ReadWriteCloser: &chunks{c: c.in}})
		if err != nil || string(got) != c.want {
			t.Errorf("%q: %q, %v", c.in, got, err)
		}
	}
}
