package unsit

// Method 1: RLE (Run-Length Encoding) using RLE90 scheme
// This is the classic StuffIt RLE format where 0x90 is the escape byte.
//
// Encoding rules:
// - 0x90 0x00: emit literal 0x90
// - 0x90 N (N > 0): repeat previous byte N-1 more times
// - Any other byte: emit literally

const rleEscape = 0x90

func decompressMethod1(data []byte, uncompLen int) ([]byte, error) {
	if len(data) == 0 || uncompLen == 0 {
		return []byte{}, nil
	}

	output := make([]byte, 0, uncompLen)
	var lastByte byte

	for i := 0; i < len(data) && len(output) < uncompLen; {
		b := data[i]
		i++

		if b == rleEscape {
			if i >= len(data) {
				break
			}
			count := data[i]
			i++

			if count == 0 {
				// Literal 0x90
				output = append(output, rleEscape)
				lastByte = rleEscape
			} else {
				// Repeat lastByte count-1 more times (total count occurrences including original)
				for j := 0; j < int(count)-1 && len(output) < uncompLen; j++ {
					output = append(output, lastByte)
				}
			}
		} else {
			output = append(output, b)
			lastByte = b
		}
	}

	return output, nil
}
