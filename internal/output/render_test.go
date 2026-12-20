package output

import (
	"bytes"
	"testing"
	"time"
)

func BenchmarkRenderSuccess(b *testing.B) {
	var buf bytes.Buffer
	r := NewRenderer(&buf, &bytes.Buffer{}, true, false)
	env := NewEnvelope("bench", "default", SchemaVersion, "req", map[string]any{"items": []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, "status": "ok"}, time.Millisecond)
	b.ReportAllocs()
	for b.Loop() {
		buf.Reset()
		r.RenderSuccess(env)
	}
}
