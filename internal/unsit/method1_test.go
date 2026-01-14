package unsit

import (
	"bytes"
	"testing"
)

func TestDecompressMethod1_RLE(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		uncompLen int
		expected  []byte
	}{
		{
			name:      "no compression needed - plain bytes",
			input:     []byte("Hello"),
			uncompLen: 5,
			expected:  []byte("Hello"),
		},
		{
			name:      "literal 0x90 escape",
			input:     []byte{0x90, 0x00}, // 0x90 0x00 = literal 0x90
			uncompLen: 1,
			expected:  []byte{0x90},
		},
		{
			name:      "simple run - repeat 'A' 5 times",
			input:     []byte{'A', 0x90, 5}, // A followed by repeat 4 more times (5-1=4)
			uncompLen: 5,
			expected:  []byte("AAAAA"),
		},
		{
			name:      "mixed content",
			input:     []byte{'H', 'e', 'l', 'l', 0x90, 3, 'o'}, // "Hell" + 2 more 'l's + "o" = "Hellllo"
			uncompLen: 7,
			expected:  []byte("Hellllo"),
		},
		{
			name:      "multiple runs",
			input:     []byte{'A', 0x90, 4, 'B', 0x90, 3}, // AAAA + BBB
			uncompLen: 7,
			expected:  []byte("AAAABBB"),
		},
		{
			name:      "run after literal 0x90",
			input:     []byte{0x90, 0x00, 0x90, 3}, // literal 0x90, then repeat it 2 more times
			uncompLen: 3,
			expected:  []byte{0x90, 0x90, 0x90},
		},
		{
			name:      "empty input",
			input:     []byte{},
			uncompLen: 0,
			expected:  []byte{},
		},
		{
			name:      "truncate to uncompLen",
			input:     []byte{'A', 0x90, 10}, // Would produce 10 A's
			uncompLen: 5,                     // But we only want 5
			expected:  []byte("AAAAA"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := decompressMethod1(tt.input, tt.uncompLen)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("got %v (%q), want %v (%q)", result, string(result), tt.expected, string(tt.expected))
			}
		})
	}
}
