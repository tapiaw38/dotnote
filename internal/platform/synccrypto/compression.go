package synccrypto

import (
	"bytes"
	"compress/gzip"
	"io"
)

const MaxDecompressedSize = 16 << 20

func Compress(content []byte) ([]byte, error) {
	if len(content) > MaxDecompressedSize {
		return nil, ErrInvalid
	}
	var out bytes.Buffer
	writer := gzip.NewWriter(&out)
	if _, err := writer.Write(content); err != nil {
		return nil, ErrInvalid
	}
	if err := writer.Close(); err != nil {
		return nil, ErrInvalid
	}
	return out.Bytes(), nil
}

func Decompress(content []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		return nil, ErrInvalid
	}
	defer reader.Close()
	out, err := io.ReadAll(io.LimitReader(reader, MaxDecompressedSize+1))
	if err != nil || len(out) > MaxDecompressedSize {
		return nil, ErrInvalid
	}
	return out, nil
}
