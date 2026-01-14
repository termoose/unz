package unsit

import (
	"bytes"
	"testing"
)

func TestDecompressMethod3_Huffman(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		uncompLen int
		expected  []byte
	}{
		{
			name:      "empty input",
			input:     []byte{},
			uncompLen: 0,
			expected:  []byte{},
		},
		{
			name: "single-node tree (all same byte)",
			// Tree: 1-bit (leaf) + 8 bits for 'A' = 1_01000001
			// Big-endian: 10100000 1xxxxxxx = 0xA0, 0x80 (with padding)
			// Actually: bit 0 = 1 (leaf), bits 1-8 = 01000001 ('A')
			// In BE byte order: [1][0][1][0][0][0][0][0] [1]...
			// First byte: 1 0100000 = 0xA0, second byte starts with last bit of A (1)
			input:     []byte{0xA0, 0x80},
			uncompLen: 5,
			expected:  []byte("AAAAA"),
		},
		{
			name: "two-symbol tree",
			// Tree with 'A' on left, 'B' on right:
			// bit 0: 0 (branch node)
			// bit 1: 1 (leaf marker for left)
			// bits 2-9: 01000001 ('A' = 0x41, MSB first)
			// bit 10: 1 (leaf marker for right)
			// bits 11-18: 01000010 ('B' = 0x42, MSB first)
			// Then data: 0=A, 1=B, 0=A, 1=B (bits 19-22)
			//
			// Byte 0 (bits 0-7): 0 1 010000 = 0x50
			// Byte 1 (bits 8-15): 01 1 01000 = 0x68
			// Byte 2 (bits 16-23): 010 01010 = 0x4A (last 3 of B + ABAB data)
			input:     []byte{0x50, 0x68, 0x4A},
			uncompLen: 4,
			expected:  []byte("ABAB"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := decompressMethod3(tt.input, tt.uncompLen)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("got %v (%q), want %v (%q)", result, string(result), tt.expected, string(tt.expected))
			}
		})
	}
}

// TestHuffmanClassicDecoder_ReadTree tests tree reading
func TestHuffmanClassicDecoder_ReadTree(t *testing.T) {
	t.Run("single leaf tree", func(t *testing.T) {
		// 1 (leaf marker) + 'A' (0x41) in big-endian
		// Bit pattern: 1_01000001 = 10100000 1xxxxxxx
		data := []byte{0xA0, 0x80}
		decoder := newHuffmanClassicDecoder(data)

		tree, err := decoder.readTree()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !tree.isLeaf {
			t.Error("expected leaf node")
		}
		if tree.value != 'A' {
			t.Errorf("got value %c, want 'A'", tree.value)
		}
	})

	t.Run("simple branch with two leaves", func(t *testing.T) {
		// Tree: 0 (branch) + left:1_01000001('A') + right:1_01000010('B')
		// 19 bits total for tree structure:
		// Byte 0 (bits 0-7): 0 1 010000 = 0x50
		// Byte 1 (bits 8-15): 01 1 01000 = 0x68
		// Byte 2 (bits 16-18): 010 = 0x40 (only need 3 more bits, rest is padding)
		data := []byte{0x50, 0x68, 0x40}
		decoder := newHuffmanClassicDecoder(data)

		tree, err := decoder.readTree()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tree.isLeaf {
			t.Error("expected branch node at root")
		}
		if tree.left == nil || !tree.left.isLeaf || tree.left.value != 'A' {
			t.Errorf("left child: got %+v, want leaf 'A'", tree.left)
		}
		if tree.right == nil || !tree.right.isLeaf || tree.right.value != 'B' {
			t.Errorf("right child: got %+v, want leaf 'B'", tree.right)
		}
	})
}

// TestHuffmanDecompress_Integration tests full decompression
func TestHuffmanDecompress_Integration(t *testing.T) {
	t.Run("decompress single repeated byte", func(t *testing.T) {
		// Single-node tree for 'X' (0x58)
		// Tree: 1 01011000 = 10101100 0xxxxxxx = 0xAC 0x00
		data := []byte{0xAC, 0x00}
		result, err := decompressMethod3(data, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := []byte("XXXXXXXXXX")
		if !bytes.Equal(result, expected) {
			t.Errorf("got %q, want %q", string(result), string(expected))
		}
	})
}
