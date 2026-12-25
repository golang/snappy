package snappy

import (
	"bytes"
	"io"
	"testing"
)

// NewBufferedWriter's doc comment told users that Close is required "to
// guarantee all data has been forwarded". That is not true: Flush already
// forwards every buffered byte, and Close only calls Flush and then marks the
// writer closed. A caller that needs the writer to stay usable therefore only
// needs Flush.
func TestBufferedWriterFlushForwardsEverything(t *testing.T) {
	var buf bytes.Buffer
	w := NewBufferedWriter(&buf)

	payload := bytes.Repeat([]byte("snappy flush test payload. "), 500)
	if _, err := w.Write(payload); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := w.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	// Nothing beyond Flush has been called, so the stream must already decode
	// in full.
	first := append([]byte(nil), buf.Bytes()...)
	got, err := io.ReadAll(NewReader(bytes.NewReader(first)))
	if err != nil {
		t.Fatalf("decoding the flushed stream failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("round trip through Flush alone lost data: got %d bytes, want %d", len(got), len(payload))
	}

	// And the writer is still usable, which Close would have forbidden.
	if _, err := w.Write([]byte("more")); err != nil {
		t.Fatalf("Write after Flush: %v", err)
	}
	if err := w.Flush(); err != nil {
		t.Fatalf("second Flush: %v", err)
	}

	rest, err := io.ReadAll(NewReader(bytes.NewReader(buf.Bytes())))
	if err != nil {
		t.Fatalf("decoding after a second flush failed: %v", err)
	}
	if want := append(append([]byte{}, payload...), []byte("more")...); !bytes.Equal(rest, want) {
		t.Fatalf("round trip after a second write lost data: got %d bytes, want %d", len(rest), len(want))
	}

	// Close still works, for callers that do not intend to reuse the writer.
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
