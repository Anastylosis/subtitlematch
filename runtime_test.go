package subtitlematch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"time"
	"unicode/utf16"
)

func mins(m, s int) time.Duration {
	return time.Duration(m)*time.Minute + time.Duration(s)*time.Second
}

func TestRuntime(t *testing.T) {
	srt := `1
00:00:01,000 --> 00:00:02,500
Hello.

2
01:41:47,100 --> 01:41:48,980
Goodbye.
`
	got, err := Runtime(strings.NewReader(srt))
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Hour + mins(41, 48) + 980*time.Millisecond; got != want {
		t.Errorf("Runtime = %v, want %v", got, want)
	}
}

// Cues are not always in order; the maximum must win, not the last line.
func TestRuntime_UnorderedCues(t *testing.T) {
	srt := `1
00:20:00,000 --> 00:20:01,000
later

2
00:00:06,000 --> 00:00:07,000
credits
`
	got, err := Runtime(strings.NewReader(srt))
	if err != nil || got != mins(20, 1) {
		t.Errorf("Runtime = (%v, %v), want 20m1s", got, err)
	}
}

func TestRuntime_NoTimestamps(t *testing.T) {
	if _, err := Runtime(strings.NewReader("not a subtitle")); !errors.Is(err, ErrNoCues) {
		t.Errorf("no cues: %v", err)
	}
}

func TestRuntimeFit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sub, scn time.Duration
		wantPos  bool
	}{
		{"just before the end", mins(10, 52), mins(10, 54), true},
		{"way short", mins(10, 0), mins(40, 0), false},
		{"small overrun tolerated", mins(25, 6), mins(24, 59), true},
		{"large overrun rejected", mins(30, 0), mins(20, 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := RuntimeFit(tc.sub, tc.scn)
			if (got > 0) != tc.wantPos {
				t.Errorf("RuntimeFit = %v, wantPositive=%v", got, tc.wantPos)
			}
		})
	}
}

func TestRuntime_Formats(t *testing.T) {
	srt := "1\r\n00:00:01,000 --> 00:10:04,000\r\nHi 🎬\r\n"
	for _, tc := range []struct {
		name, text string
		want       time.Duration
	}{
		{"vtt without hours", "WEBVTT\n\n00:01.000 --> 00:04.000\nHi\n\n41:58.000 --> 42:00.500 line:90%\nBye\n", mins(42, 0) + 500*time.Millisecond},
		{"ass", "[Events]\nDialogue: 0,0:01:02.50,0:01:04.25,Default,,0,0,0,,at 09:10:11.00\n", mins(1, 4) + 250*time.Millisecond},
		{"subviewer", "00:00:01.00,00:00:04.00\nHi\n", 4 * time.Second},
		{"time in dialogue", "1\n00:00:01,000 --> 00:00:04,000\nMeet me at 12:30:45.5 sharp\n", 4 * time.Second},
		{"utf-8 mark", "\ufeff" + srt, mins(10, 4)},
		{"utf-16 le", encodeUTF16(binary.LittleEndian, srt), mins(10, 4)},
		{"utf-16 be", encodeUTF16(binary.BigEndian, srt), mins(10, 4)},
	} {
		if got, err := Runtime(strings.NewReader(tc.text)); err != nil || got != tc.want {
			t.Errorf("%s: Runtime = (%v, %v), want %v", tc.name, got, err, tc.want)
		}
	}
}

func TestRuntime_UnreadableStreamIsUnknown(t *testing.T) {
	head := "1\n00:00:01,000 --> 00:00:04,000\nHi\n"
	broken := io.MultiReader(strings.NewReader(head), iotest.ErrReader(errors.New("gone")))
	if d, err := Runtime(broken); err == nil {
		t.Errorf("read error: Runtime = %v, want an error", d)
	}
	long := head + strings.Repeat("y", 5<<20) + "\n01:30:00,000 --> 01:30:04,000\nBye\n"
	if d, err := Runtime(strings.NewReader(long)); err == nil {
		t.Errorf("over-long line: Runtime = %v, want an error", d)
	}
}

func encodeUTF16(order binary.AppendByteOrder, s string) string {
	b := order.AppendUint16(nil, 0xFEFF)
	for _, u := range utf16.Encode([]rune(s)) {
		b = order.AppendUint16(b, u)
	}
	return string(b)
}

func TestRuntime_OldLineEndings(t *testing.T) {
	in := "1\r00:00:01,000 --> 00:00:04,000\rHi\r\r2\r00:10:01,000 --> 00:10:04,000\rBye\r"
	if d, err := Runtime(strings.NewReader(in)); err != nil || d != 604*time.Second {
		t.Errorf("Runtime = %v, %v, want 10m4s", d, err)
	}
}

func TestRuntimeFit_SubtitleOutlivesShortClip(t *testing.T) {
	if fit, _ := RuntimeFit(45*time.Second, 30*time.Second); fit != 0 {
		t.Errorf("fit = %v, want 0", fit)
	}
}

func TestRuntime_UTF16WithAStrayByte(t *testing.T) {
	file := []byte{0xFF, 0xFE}
	for _, r := range "1\n00:00:01,000 --> 00:19:50,000\nHello\n" {
		file = append(file, byte(r), 0)
	}
	if d, err := Runtime(bytes.NewReader(append(file, '\n'))); err != nil || d != 19*time.Minute+50*time.Second {
		t.Errorf("%v, %v", d, err)
	}
	broken := errors.New("broken")
	if _, err := Runtime(io.MultiReader(bytes.NewReader(file), iotest.ErrReader(broken))); !errors.Is(err, broken) {
		t.Errorf("a real error: %v", err)
	}
}
