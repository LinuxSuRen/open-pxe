package logbuf

import (
	"bytes"
	"strings"
	"sync"
)

// Buffer keeps the most recent log lines for display in the web console.
type Buffer struct {
	mu    sync.Mutex
	lines []string
	limit int
	part  []byte
}

func New(limit int) *Buffer {
	if limit <= 0 {
		limit = 500
	}
	return &Buffer{limit: limit}
}

func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.part = append(b.part, p...)
	for {
		i := bytes.IndexByte(b.part, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(b.part[:i]), "\r")
		b.part = b.part[i+1:]
		b.append(line)
	}
	if len(b.part) > 64*1024 {
		b.append(string(b.part))
		b.part = nil
	}
	return len(p), nil
}

func (b *Buffer) append(line string) {
	b.lines = append(b.lines, line)
	if len(b.lines) > b.limit {
		b.lines = b.lines[len(b.lines)-b.limit:]
	}
}

func (b *Buffer) Lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.lines))
	copy(out, b.lines)
	if len(b.part) > 0 {
		out = append(out, string(b.part))
	}
	return out
}

func (b *Buffer) Tail(n int) []string {
	lines := b.Lines()
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}
