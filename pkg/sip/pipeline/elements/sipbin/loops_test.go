package sipbin

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/livekit/protocol/livekit"
	"github.com/stretchr/testify/require"
)

func trackLoops() int {
	buf := make([]byte, 1<<20)
	stacks := string(buf[:runtime.Stack(buf, true)])
	return strings.Count(stacks, "(*SipTrack).StartPeriodicKeyframe.func") + strings.Count(stacks, "(*SipTrack).StartLinkFeedback.func")
}

// TestTrackLoopsStopWithBin checks that the keyframe and link feedback loops
// of a track end when the bin shuts down, even if the track is never cleaned
// up individually.
func TestTrackLoopsStopWithBin(t *testing.T) {
	e := &SipBin{}
	track := &SipTrack{Kind: livekit.TrackSource_CAMERA}
	track.StartPeriodicKeyframe(e, nil, 0)
	track.StartLinkFeedback(e, nil)
	require.Eventually(t, func() bool { return trackLoops() == 2 }, time.Second, 10*time.Millisecond, "both loops running")

	e.closing.Break()
	require.Eventually(t, func() bool { return trackLoops() == 0 }, time.Second, 10*time.Millisecond, "loops must exit when the bin closes")
}
