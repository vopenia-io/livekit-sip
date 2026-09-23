package livekitbin

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/go-gst/go-gst/gst"
	protoCodecs "github.com/livekit/protocol/codecs"
	"github.com/livekit/protocol/codecs/mime"
	"github.com/livekit/protocol/livekit"
	"github.com/pion/webrtc/v4"
)

var redPayloadType = int(protoCodecs.RedCodecParameters.PayloadType)

// audioCodecMimeTypes lists the audio codecs offered to the SFU, RED right after Opus when enabled.
func audioCodecMimeTypes(red bool) []string {
	out := make([]string, 0, len(AudioCodecMimeTypes)+1)
	for _, mimeType := range AudioCodecMimeTypes {
		out = append(out, mimeType)
		if red && mimeType == webrtc.MimeTypeOpus {
			out = append(out, mime.MimeTypeRED.String())
		}
	}
	return out
}

func isRedMimeType(mimeType string) bool {
	return strings.EqualFold(mimeType, mime.MimeTypeRED.String())
}

// redPrimaryPayloadType reads the primary payload type from a RED fmtp line such as "111/111".
func redPrimaryPayloadType(fmtp string) (uint8, bool) {
	first, _, _ := strings.Cut(strings.TrimSpace(fmtp), "/")
	pt, err := strconv.ParseUint(strings.TrimSpace(first), 10, 7)
	if err != nil {
		return 0, false
	}
	return uint8(pt), true
}

func isAudioSource(kind livekit.TrackSource) bool {
	return kind == livekit.TrackSource_MICROPHONE || kind == livekit.TrackSource_SCREEN_SHARE_AUDIO
}

// newRedDecoder creates the rtpreddec that rebuilds lost primary packets from the RED blocks of the following ones.
func newRedDecoder(kind livekit.TrackSource) (*gst.Element, error) {
	dec, err := gst.NewElementWithName("rtpreddec", fmt.Sprintf("%s_red_dec", kind.String()))
	if err != nil {
		return nil, err
	}
	if err := dec.SetProperty("pt", redPayloadType); err != nil {
		return nil, err
	}
	return dec, nil
}

// redReceived returns the number of RED packets the decoder of a funnel has seen.
func redReceived(f *LivekitBinTrackFunnel) uint {
	if f == nil || f.RedDec == nil {
		return 0
	}
	v, err := f.RedDec.GetProperty("received")
	if err != nil {
		return 0
	}
	n, _ := v.(uint)
	return n
}
