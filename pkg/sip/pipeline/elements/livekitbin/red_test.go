package livekitbin

import (
	"testing"

	"github.com/pion/webrtc/v4"
)

func TestAudioCodecMimeTypes(t *testing.T) {
	withRED := audioCodecMimeTypes(true)
	if len(withRED) != len(AudioCodecMimeTypes)+1 {
		t.Fatalf("expected %d codecs with RED, got %v", len(AudioCodecMimeTypes)+1, withRED)
	}
	if withRED[0] != webrtc.MimeTypeOpus || withRED[1] != "audio/red" {
		t.Fatalf("expected RED right after Opus, got %v", withRED)
	}

	withoutRED := audioCodecMimeTypes(false)
	if len(withoutRED) != len(AudioCodecMimeTypes) {
		t.Fatalf("expected %d codecs without RED, got %v", len(AudioCodecMimeTypes), withoutRED)
	}
	for _, m := range withoutRED {
		if isRedMimeType(m) {
			t.Fatalf("RED must not be offered when disabled, got %v", withoutRED)
		}
	}
}

func TestRedPrimaryPayloadType(t *testing.T) {
	cases := []struct {
		fmtp string
		pt   uint8
		ok   bool
	}{
		{"111/111", 111, true},
		{"111", 111, true},
		{" 96/96/96 ", 96, true},
		{"", 0, false},
		{"abc/111", 0, false},
		{"200/200", 0, false},
	}
	for _, c := range cases {
		pt, ok := redPrimaryPayloadType(c.fmtp)
		if ok != c.ok || pt != c.pt {
			t.Errorf("redPrimaryPayloadType(%q) = %d,%v want %d,%v", c.fmtp, pt, ok, c.pt, c.ok)
		}
	}
}

func TestIsRedMimeType(t *testing.T) {
	if !isRedMimeType("audio/red") || !isRedMimeType("Audio/RED") {
		t.Fatal("audio/red must be recognised case-insensitively")
	}
	if isRedMimeType(webrtc.MimeTypeOpus) {
		t.Fatal("opus is not RED")
	}
}
