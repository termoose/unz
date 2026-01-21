package unsit

import "fmt"

// Method 2: LZC (14-bit LZW compression, like Unix compress)
// This is the classic LZW algorithm used by the Unix 'compress' utility.
// StuffIt uses 14-bit maximum code size.

const (
	lzcMaxBits  = 14
	lzcInitBits = 9
	lzcClear    = 256
	lzcFirst    = 257
)

func decompressMethod2(data []byte, uncompLen int) ([]byte, error) {
	if len(data) == 0 || uncompLen == 0 {
		return []byte{}, nil
	}

	decoder := newLZCDecoder(data, lzcMaxBits)
	return decoder.decompress(uncompLen)
}

type lzcDecoder struct {
	data     []byte
	pos      int
	bitBuf   uint32
	bitsLeft int

	maxBits    int
	nBits      int
	maxCode    int
	maxMaxCode int

	// Dictionary tables
	prefix []int
	suffix []byte

	freeEnt int
}

func newLZCDecoder(data []byte, maxBits int) *lzcDecoder {
	maxMaxCode := 1 << maxBits

	// Initialize dictionary with single-byte entries
	prefix := make([]int, maxMaxCode)
	suffix := make([]byte, maxMaxCode)
	for i := range 256 {
		prefix[i] = -1
		suffix[i] = byte(i)
	}

	return &lzcDecoder{
		data:       data,
		maxBits:    maxBits,
		nBits:      lzcInitBits,
		maxCode:    (1 << lzcInitBits) - 1,
		maxMaxCode: maxMaxCode,
		prefix:     prefix,
		suffix:     suffix,
		freeEnt:    lzcFirst,
	}
}

func (d *lzcDecoder) getCode() int {
	// Read nBits bits in little-endian order (VAX byte order like Unix compress)
	for d.bitsLeft < d.nBits {
		if d.pos >= len(d.data) {
			return -1
		}
		d.bitBuf |= uint32(d.data[d.pos]) << d.bitsLeft
		d.pos++
		d.bitsLeft += 8
	}

	code := int(d.bitBuf & uint32((1<<d.nBits)-1))
	d.bitBuf >>= d.nBits
	d.bitsLeft -= d.nBits

	return code
}

func (d *lzcDecoder) decompress(uncompLen int) ([]byte, error) {
	output := make([]byte, 0, uncompLen)

	// Stack for decoding strings (max depth is maxMaxCode)
	stack := make([]byte, d.maxMaxCode)

	// Get first code
	code := d.getCode()
	if code < 0 {
		return output, nil
	}

	if code >= 256 {
		return nil, fmt.Errorf("LZC: first code must be a literal byte")
	}

	oldCode := code
	finChar := byte(code)
	output = append(output, finChar)

	for len(output) < uncompLen {
		code = d.getCode()
		if code < 0 {
			break
		}

		// Handle CLEAR code
		if code == lzcClear {
			// Reset to initial state
			d.nBits = lzcInitBits
			d.maxCode = (1 << lzcInitBits) - 1
			d.freeEnt = lzcFirst
			d.bitBuf = 0
			d.bitsLeft = 0

			code = d.getCode()
			if code < 0 {
				break
			}
			if code >= 256 {
				return nil, fmt.Errorf("LZC: code after CLEAR must be a literal byte")
			}
			oldCode = code
			finChar = byte(code)
			output = append(output, finChar)
			continue
		}

		inCode := code

		// Special case: code not in dictionary yet (KwKwK case)
		stackPtr := 0
		if code >= d.freeEnt {
			if code > d.freeEnt {
				return nil, fmt.Errorf("LZC: invalid code %d (freeEnt=%d)", code, d.freeEnt)
			}
			stack[stackPtr] = finChar
			stackPtr++
			code = oldCode
		}

		// Decode string for this code
		for code >= 256 {
			if code >= d.maxMaxCode {
				return nil, fmt.Errorf("LZC: code out of range")
			}
			stack[stackPtr] = d.suffix[code]
			stackPtr++
			code = d.prefix[code]
			if code < 0 {
				return nil, fmt.Errorf("LZC: invalid prefix chain")
			}
		}

		finChar = d.suffix[code]
		stack[stackPtr] = finChar
		stackPtr++

		// Output decoded string in reverse order
		for stackPtr > 0 && len(output) < uncompLen {
			stackPtr--
			output = append(output, stack[stackPtr])
		}

		// Add new entry to dictionary
		if d.freeEnt < d.maxMaxCode {
			d.prefix[d.freeEnt] = oldCode
			d.suffix[d.freeEnt] = finChar
			d.freeEnt++

			// Increase code size if needed
			if d.freeEnt > d.maxCode && d.nBits < d.maxBits {
				d.nBits++
				d.maxCode = (1 << d.nBits) - 1
			}
		}

		oldCode = inCode
	}

	return output, nil
}
