package unsit

import "fmt"

// Method 3: Classic Huffman compression
// The Huffman tree is stored recursively at the beginning of the data:
// - A 1-bit indicates a leaf node, followed by 8 bits for the byte value
// - A 0-bit indicates a branch node, followed by left subtree then right subtree
// Bit reading is big-endian (most significant bit first).

func decompressMethod3(data []byte, uncompLen int) ([]byte, error) {
	if len(data) == 0 || uncompLen == 0 {
		return []byte{}, nil
	}

	decoder := newHuffmanClassicDecoder(data)
	return decoder.decompress(uncompLen)
}

type huffmanNode struct {
	isLeaf bool
	value  byte
	left   *huffmanNode
	right  *huffmanNode
}

type huffmanClassicDecoder struct {
	data     []byte
	pos      int
	bitBuf   byte
	bitsLeft int
	root     *huffmanNode
}

func newHuffmanClassicDecoder(data []byte) *huffmanClassicDecoder {
	return &huffmanClassicDecoder{
		data: data,
	}
}

// readBit reads a single bit (big-endian order)
func (d *huffmanClassicDecoder) readBit() (int, error) {
	if d.bitsLeft == 0 {
		if d.pos >= len(d.data) {
			return 0, fmt.Errorf("unexpected end of data")
		}
		d.bitBuf = d.data[d.pos]
		d.pos++
		d.bitsLeft = 8
	}

	// Big-endian: read from MSB
	bit := (d.bitBuf >> 7) & 1
	d.bitBuf <<= 1
	d.bitsLeft--

	return int(bit), nil
}

// readByte reads 8 bits as a byte (big-endian)
func (d *huffmanClassicDecoder) readByte() (byte, error) {
	var result byte
	for i := range 8 {
		bit, err := d.readBit()
		if err != nil {
			return 0, err
		}
		result |= byte(bit) << (7 - i)
	}
	return result, nil
}

// readTree recursively reads the Huffman tree structure
func (d *huffmanClassicDecoder) readTree() (*huffmanNode, error) {
	bit, err := d.readBit()
	if err != nil {
		return nil, err
	}

	if bit == 1 {
		// Leaf node - read the byte value
		value, err := d.readByte()
		if err != nil {
			return nil, err
		}
		return &huffmanNode{isLeaf: true, value: value}, nil
	}

	// Branch node - read left and right subtrees
	left, err := d.readTree()
	if err != nil {
		return nil, err
	}

	right, err := d.readTree()
	if err != nil {
		return nil, err
	}

	return &huffmanNode{isLeaf: false, left: left, right: right}, nil
}

// decodeSymbol traverses the tree to decode one symbol
func (d *huffmanClassicDecoder) decodeSymbol() (byte, error) {
	node := d.root
	for !node.isLeaf {
		bit, err := d.readBit()
		if err != nil {
			return 0, err
		}
		if bit == 0 {
			node = node.left
		} else {
			node = node.right
		}
		if node == nil {
			return 0, fmt.Errorf("invalid Huffman tree traversal")
		}
	}
	return node.value, nil
}

func (d *huffmanClassicDecoder) decompress(uncompLen int) ([]byte, error) {
	// First, read the Huffman tree
	var err error
	d.root, err = d.readTree()
	if err != nil {
		return nil, fmt.Errorf("failed to read Huffman tree: %w", err)
	}

	// Handle degenerate case: single-node tree (all bytes are the same)
	if d.root.isLeaf {
		output := make([]byte, uncompLen)
		for i := range output {
			output[i] = d.root.value
		}
		return output, nil
	}

	// Decode symbols
	output := make([]byte, 0, uncompLen)
	for len(output) < uncompLen {
		sym, err := d.decodeSymbol()
		if err != nil {
			// If we hit end of data, return what we have
			break
		}
		output = append(output, sym)
	}

	return output, nil
}
