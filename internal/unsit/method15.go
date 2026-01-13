package unsit

import "fmt"

// Method 15: Arsenic compression (BWT + MTF + RLE + Arithmetic coding)

func decompressMethod15(data []byte, uncompLen int) ([]byte, error) {
	if len(data) == 0 || uncompLen == 0 {
		return []byte{}, nil
	}

	decoder := newArsenicDecoder(data)
	return decoder.decompress(uncompLen)
}

// Arithmetic coding constants
const (
	arithBits = 26
	arithOne  = 1 << (arithBits - 1)
	arithHalf = 1 << (arithBits - 2)
)

type arithmeticModel struct {
	firstSymbol    uint16
	numSymbols     int
	frequencies    []uint16
	totalFrequency uint32
	increment      uint16
	limit          uint32
}

func newArithmeticModel(firstSymbol uint16, numSymbols int, increment uint16, limit uint32) *arithmeticModel {
	frequencies := make([]uint16, numSymbols)
	for i := range frequencies {
		frequencies[i] = increment
	}
	return &arithmeticModel{
		firstSymbol:    firstSymbol,
		numSymbols:     numSymbols,
		frequencies:    frequencies,
		totalFrequency: uint32(numSymbols) * uint32(increment),
		increment:      increment,
		limit:          limit,
	}
}

func (m *arithmeticModel) reset() {
	m.totalFrequency = uint32(m.numSymbols) * uint32(m.increment)
	for i := range m.frequencies {
		m.frequencies[i] = m.increment
	}
}

func (m *arithmeticModel) update(symIdx int) {
	m.frequencies[symIdx] += m.increment
	m.totalFrequency += uint32(m.increment)
	if m.totalFrequency > m.limit {
		m.totalFrequency = 0
		for i := range m.frequencies {
			m.frequencies[i] = (m.frequencies[i] + 1) >> 1
			m.totalFrequency += uint32(m.frequencies[i])
		}
	}
}

type arithmeticDecoder struct {
	reader    *arithBitReader
	rangeVal  uint32
	code      uint32
}

type arithBitReader struct {
	data      []byte
	pos       int
	bitBuf    uint64
	bitsInBuf uint32
}

func newArithBitReader(data []byte) *arithBitReader {
	return &arithBitReader{data: data}
}

func (r *arithBitReader) readBitBE() bool {
	if r.bitsInBuf == 0 {
		if r.pos < len(r.data) {
			r.bitBuf = uint64(r.data[r.pos])
			r.pos++
			r.bitsInBuf = 8
		} else {
			return false
		}
	}
	res := (r.bitBuf & (1 << (r.bitsInBuf - 1))) != 0
	r.bitsInBuf--
	return res
}

func newArithmeticDecoder(data []byte) *arithmeticDecoder {
	reader := newArithBitReader(data)
	var code uint32
	for i := 0; i < arithBits; i++ {
		code = (code << 1)
		if reader.readBitBE() {
			code |= 1
		}
	}
	return &arithmeticDecoder{
		reader:   reader,
		rangeVal: arithOne,
		code:     code,
	}
}

func (d *arithmeticDecoder) nextSymbol(model *arithmeticModel) uint16 {
	freq := d.code / (d.rangeVal / model.totalFrequency)
	var cumulative uint32
	var n int
	for n = 0; n < model.numSymbols-1; n++ {
		if cumulative+uint32(model.frequencies[n]) > freq {
			break
		}
		cumulative += uint32(model.frequencies[n])
	}

	symSize := uint32(model.frequencies[n])
	symTot := model.totalFrequency

	renormFactor := d.rangeVal / symTot
	lowIncr := renormFactor * cumulative
	d.code -= lowIncr
	if cumulative+symSize == symTot {
		d.rangeVal -= lowIncr
	} else {
		d.rangeVal = symSize * renormFactor
	}

	for d.rangeVal <= arithHalf {
		d.rangeVal <<= 1
		d.code = (d.code << 1)
		if d.reader.readBitBE() {
			d.code |= 1
		}
	}

	res := model.firstSymbol + uint16(n)
	model.update(n)
	return res
}

func (d *arithmeticDecoder) readBitString(model *arithmeticModel, n uint32) uint32 {
	var res uint32
	for i := uint32(0); i < n; i++ {
		if d.nextSymbol(model) != 0 {
			res |= 1 << i
		}
	}
	return res
}

type arsenicDecoder struct {
	decoder *arithmeticDecoder
}

func newArsenicDecoder(data []byte) *arsenicDecoder {
	return &arsenicDecoder{
		decoder: newArithmeticDecoder(data),
	}
}

func (a *arsenicDecoder) decompress(uncompLen int) ([]byte, error) {
	output := make([]byte, 0, uncompLen)
	initialModel := newArithmeticModel(0, 2, 1, 256)

	// Check signature "As"
	if a.decoder.readBitString(initialModel, 8) != uint32('A') {
		return nil, fmt.Errorf("invalid Arsenic signature (A)")
	}
	if a.decoder.readBitString(initialModel, 8) != uint32('s') {
		return nil, fmt.Errorf("invalid Arsenic signature (s)")
	}

	blockBits := a.decoder.readBitString(initialModel, 4) + 9
	blockSize := 1 << blockBits

	selectorModel := newArithmeticModel(0, 11, 8, 1024)
	mtfModels := []*arithmeticModel{
		newArithmeticModel(2, 2, 8, 1024),
		newArithmeticModel(4, 4, 4, 1024),
		newArithmeticModel(8, 8, 4, 1024),
		newArithmeticModel(16, 16, 4, 1024),
		newArithmeticModel(32, 32, 2, 1024),
		newArithmeticModel(64, 64, 2, 1024),
		newArithmeticModel(128, 128, 1, 1024),
	}

	for len(output) < uncompLen {
		if a.decoder.nextSymbol(initialModel) != 0 {
			break
		}

		randomized := a.decoder.nextSymbol(initialModel) != 0
		transformIndexStart := int(a.decoder.readBitString(initialModel, blockBits))

		block := make([]byte, 0, blockSize)
		mtf := make([]byte, 256)
		for i := range mtf {
			mtf[i] = byte(i)
		}

		for {
			sel := int(a.decoder.nextSymbol(selectorModel))
			if sel <= 1 {
				zeroState := 1
				zeroCount := 0
				currentSel := sel
				for currentSel < 2 {
					if currentSel == 0 {
						zeroCount += zeroState
					} else {
						zeroCount += 2 * zeroState
					}
					zeroState *= 2
					currentSel = int(a.decoder.nextSymbol(selectorModel))
				}
				sym := mtf[0]
				for i := 0; i < zeroCount; i++ {
					block = append(block, sym)
				}
				if currentSel == 10 {
					break
				}
				var symbol int
				if currentSel == 2 {
					symbol = 1
				} else {
					symbol = int(a.decoder.nextSymbol(mtfModels[currentSel-3]))
				}
				val := mtf[symbol]
				copy(mtf[1:symbol+1], mtf[0:symbol])
				mtf[0] = val
				block = append(block, val)
			} else if sel == 10 {
				break
			} else {
				var symbol int
				if sel == 2 {
					symbol = 1
				} else {
					symbol = int(a.decoder.nextSymbol(mtfModels[sel-3]))
				}
				val := mtf[symbol]
				copy(mtf[1:symbol+1], mtf[0:symbol])
				mtf[0] = val
				block = append(block, val)
			}
		}

		if transformIndexStart >= len(block) {
			break
		}

		selectorModel.reset()
		for _, m := range mtfModels {
			m.reset()
		}

		// Inverse BWT transform
		transform := make([]int, len(block))

		// Build histogram
		counts := make([]int, 256)
		for _, b := range block {
			counts[b]++
		}

		// Compute prefix sums
		sum := 0
		startPos := make([]int, 256)
		for i := 0; i < 256; i++ {
			startPos[i] = sum
			sum += counts[i]
		}

		// Build transform vector
		currentPosInCounts := make([]int, 256)
		copy(currentPosInCounts, startPos)
		for i, b := range block {
			transform[currentPosInCounts[b]] = i
			currentPosInCounts[b]++
		}

		// Decode output
		byteCount := 0
		idx := transformIndexStart
		count := 0
		var last byte
		repeat := 0
		randIdx := 0
		randVal := int(randomizationTable[0])

		for (byteCount < len(block) || repeat > 0) && len(output) < uncompLen {
			if repeat > 0 {
				output = append(output, last)
				repeat--
			} else {
				idx = transform[idx]
				b := block[idx]

				if randomized && randVal == byteCount {
					b ^= 1
					randIdx = (randIdx + 1) & 255
					randVal += int(randomizationTable[randIdx])
				}
				byteCount++

				if count == 4 {
					count = 0
					if b == 0 {
						continue
					}
					repeat = int(b) - 1
					output = append(output, last)
				} else {
					if b == last {
						count++
					} else {
						count = 1
						last = b
					}
					output = append(output, b)
				}
			}
		}
	}

	return output, nil
}

var randomizationTable = [256]uint16{
	0xee, 0x56, 0xf8, 0xc3, 0x9d, 0x9f, 0xae, 0x2c, 0xad, 0xcd, 0x24, 0x9d, 0xa6, 0x101, 0x18, 0xb9,
	0xa1, 0x82, 0x75, 0xe9, 0x9f, 0x55, 0x66, 0x6a, 0x86, 0x71, 0xdc, 0x84, 0x56, 0x96, 0x56, 0xa1,
	0x84, 0x78, 0xb7, 0x32, 0x6a, 0x3, 0xe3, 0x2, 0x11, 0x101, 0x8, 0x44, 0x83, 0x100, 0x43, 0xe3,
	0x1c, 0xf0, 0x86, 0x6a, 0x6b, 0xf, 0x3, 0x2d, 0x86, 0x17, 0x7b, 0x10, 0xf6, 0x80, 0x78, 0x7a,
	0xa1, 0xe1, 0xef, 0x8c, 0xf6, 0x87, 0x4b, 0xa7, 0xe2, 0x77, 0xfa, 0xb8, 0x81, 0xee, 0x77, 0xc0,
	0x9d, 0x29, 0x20, 0x27, 0x71, 0x12, 0xe0, 0x6b, 0xd1, 0x7c, 0xa, 0x89, 0x7d, 0x87, 0xc4, 0x101,
	0xc1, 0x31, 0xaf, 0x38, 0x3, 0x68, 0x1b, 0x76, 0x79, 0x3f, 0xdb, 0xc7, 0x1b, 0x36, 0x7b, 0xe2,
	0x63, 0x81, 0xee, 0xc, 0x63, 0x8b, 0x78, 0x38, 0x97, 0x9b, 0xd7, 0x8f, 0xdd, 0xf2, 0xa3, 0x77,
	0x8c, 0xc3, 0x39, 0x20, 0xb3, 0x12, 0x11, 0xe, 0x17, 0x42, 0x80, 0x2c, 0xc4, 0x92, 0x59, 0xc8,
	0xdb, 0x40, 0x76, 0x64, 0xb4, 0x55, 0x1a, 0x9e, 0xfe, 0x5f, 0x6, 0x3c, 0x41, 0xef, 0xd4, 0xaa,
	0x98, 0x29, 0xcd, 0x1f, 0x2, 0xa8, 0x87, 0xd2, 0xa0, 0x93, 0x98, 0xef, 0xc, 0x43, 0xed, 0x9d,
	0xc2, 0xeb, 0x81, 0xe9, 0x64, 0x23, 0x68, 0x1e, 0x25, 0x57, 0xde, 0x9a, 0xcf, 0x7f, 0xe5, 0xba,
	0x41, 0xea, 0xea, 0x36, 0x1a, 0x28, 0x79, 0x20, 0x5e, 0x18, 0x4e, 0x7c, 0x8e, 0x58, 0x7a, 0xef,
	0x91, 0x2, 0x93, 0xbb, 0x56, 0xa1, 0x49, 0x1b, 0x79, 0x92, 0xf3, 0x58, 0x4f, 0x52, 0x9c, 0x2,
	0x77, 0xaf, 0x2a, 0x8f, 0x49, 0xd0, 0x99, 0x4d, 0x98, 0x101, 0x60, 0x93, 0x100, 0x75, 0x31, 0xce,
	0x49, 0x20, 0x56, 0x57, 0xe2, 0xf5, 0x26, 0x2b, 0x8a, 0xbf, 0xde, 0xd0, 0x83, 0x34, 0xf4, 0x17,
}
