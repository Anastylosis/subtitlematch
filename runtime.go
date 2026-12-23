package subtitlematch

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"time"
)

var (
	// cueTimeRe matches a timestamp: 01:41:48,980 or 01:41:48.980. WebVTT may
	// leave the hours out.
	cueTimeRe = regexp.MustCompile(`(?:(\d{1,3}):)?(\d{2}):(\d{2})[,.](\d{1,3})`)
	// timingLineRe matches the lines that carry cue times: SRT and VTT arrows,
	// ASS events, SubViewer pairs. A time spoken in dialogue is not one.
	timingLineRe = regexp.MustCompile(`-->|^\s*Dialogue:|^\s*\d{1,3}:\d{2}:\d{2}[,.]\d{1,3},\d{1,3}:\d{2}:`)
)

// ErrNoCues means a file without any cue time.
var ErrNoCues = errors.New("subtitlematch: no cue times")

// Runtime returns the timestamp of the last cue — an approximation of the
// video's length, and the signal that makes matching trustworthy (see
// docs/design.md).
//
// The whole stream is scanned, not just the tail: cues are not always stored
// chronologically and a trailing credit line can carry an earlier timestamp.
// The error is ErrNoCues when nothing parsable is found, or the one that stopped
// the reading: a cut-off runtime could agree with the wrong, shorter video.
func Runtime(r io.Reader) (time.Duration, error) {
	sc := bufio.NewScanner(decodeText(r))
	// Subtitle lines are short, but a malformed file can hold a very long one.
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	sc.Split(scanLines)
	var latest time.Duration
	for sc.Scan() {
		line := sc.Text()
		if !timingLineRe.MatchString(line) {
			continue
		}
		// Start and end only; what follows is text or settings.
		for _, m := range cueTimeRe.FindAllStringSubmatch(line, 2) {
			if t, good := parseCue(m); good && t > latest {
				latest = t
			}
		}
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("subtitlematch: reading cues: %w", err)
	}
	if latest == 0 {
		return 0, ErrNoCues
	}
	return latest, nil
}

// scanLines ends a line at \n or \r: some old files have only the latter.
func scanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func parseCue(m []string) (time.Duration, bool) {
	if len(m) != 5 {
		return 0, false
	}
	hours := m[1]
	if hours == "" {
		hours = "0"
	}
	h, err1 := strconv.Atoi(hours)
	mi, err2 := strconv.Atoi(m[2])
	s, err3 := strconv.Atoi(m[3])
	ms, err4 := strconv.Atoi(m[4])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, false
	}
	if mi > 59 || s > 59 {
		return 0, false
	}
	// A 2-digit fraction means centiseconds.
	if len(m[4]) == 2 {
		ms *= 10
	} else if len(m[4]) == 1 {
		ms *= 100
	}
	return time.Duration(h)*time.Hour +
		time.Duration(mi)*time.Minute +
		time.Duration(s)*time.Second +
		time.Duration(ms)*time.Millisecond, true
}

// RuntimeFit scores how well a subtitle runtime matches a scene duration.
//
// A subtitle's final cue normally ends slightly BEFORE the video does, so the
// expected delta (sceneDur - subRuntime) is small and positive. A negative
// delta means the subtitle outlives the video, which is evidence against the
// pairing rather than for it.
//
// Returns a score in [0,1] and the signed delta. A zero score means the
// runtimes are incompatible. The windows shrink with the scene: 55 seconds are
// nothing in a film and most of a short clip.
func RuntimeFit(subRuntime, sceneDur time.Duration) (score float64, delta time.Duration) {
	if subRuntime <= 0 || sceneDur <= 0 {
		return 0, 0
	}
	delta = sceneDur - subRuntime
	switch {
	case -delta > window(sceneDur, 20*time.Second, 0.05):
		return 0, delta // subtitle runs well past the end of the video
	case delta <= window(sceneDur, 20*time.Second, 0.05):
		return 1, delta
	case delta <= window(sceneDur, 60*time.Second, 0.10):
		return fitAgrees, delta
	case delta <= window(sceneDur, 180*time.Second, 0.15):
		return 0.25, delta
	default:
		return 0, delta
	}
}

// lengthFit compares the lengths of two videos. Cuts of one video differ by an
// intro or credits, in either direction.
func lengthFit(a, b time.Duration) float64 {
	switch delta := (a - b).Abs(); {
	case delta <= window(b, 20*time.Second, 0.05):
		return 1
	case delta <= window(b, 60*time.Second, 0.10):
		return 0.25
	default:
		return 0
	}
}

// fitAgrees is the lowest RuntimeFit score that counts as agreement. Below it
// the runtime neither confirms nor contradicts: long credits look like that.
const fitAgrees = 0.6

// window is a share of the scene's length, at least 5 seconds and at most limit.
func window(sceneDur, limit time.Duration, share float64) time.Duration {
	return min(limit, max(5*time.Second, time.Duration(share*float64(sceneDur))))
}
