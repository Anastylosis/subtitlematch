package subtitlematch

import (
	"bufio"
	"encoding/binary"
	"io"
	"unicode/utf16"
	"unicode/utf8"
)

// decodeText drops a byte-order mark and turns UTF-16 into UTF-8, also
// when it has no mark. Other bytes pass through unchanged.
func decodeText(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	head, _ := br.Peek(64)
	switch {
	case len(head) >= 3 && head[0] == 0xEF && head[1] == 0xBB && head[2] == 0xBF:
		_, _ = br.Discard(3)
	case len(head) >= 2 && head[0] == 0xFF && head[1] == 0xFE:
		_, _ = br.Discard(2)
		return &utf16Reader{src: br, order: binary.LittleEndian}
	case len(head) >= 2 && head[0] == 0xFE && head[1] == 0xFF:
		_, _ = br.Discard(2)
		return &utf16Reader{src: br, order: binary.BigEndian}
	}
	// Without a mark: digits and line ends have a zero for their other half.
	var even, odd int
	for i, b := range head {
		if b == 0 && i%2 == 0 {
			even++
		} else if b == 0 {
			odd++
		}
	}
	switch {
	case odd*4 > len(head) && even == 0:
		return &utf16Reader{src: br, order: binary.LittleEndian}
	case even*4 > len(head) && odd == 0:
		return &utf16Reader{src: br, order: binary.BigEndian}
	}
	return br
}

type utf16Reader struct {
	src     *bufio.Reader
	order   binary.ByteOrder
	pending []byte
	high    rune // first half of a surrogate pair, or 0
	err     error
}

func (u *utf16Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(u.pending) < len(p) && u.err == nil {
		var unit [2]byte
		for i := range unit { // half a character at the end is no error
			if unit[i], u.err = u.src.ReadByte(); u.err != nil {
				break
			}
		}
		if u.err != nil {
			break
		}
		r := rune(u.order.Uint16(unit[:]))
		switch {
		case u.high != 0:
			r, u.high = utf16.DecodeRune(u.high, r), 0
		case r >= 0xD800 && r < 0xDC00:
			u.high = r
			continue
		}
		u.pending = utf8.AppendRune(u.pending, r)
	}
	n := copy(p, u.pending)
	u.pending = u.pending[n:]
	if n == 0 {
		return 0, u.err
	}
	return n, nil
}
