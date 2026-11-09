// Copyright 2026 The tiff Authors.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tiff

// GHSA-3p97-886c-rq76: a paletted image with a pixel index beyond its ColorMap, or without a ColorMap, must be
// rejected. Before the fix, Decode returned an *image.Paletted whose At panicked, crashing callers that read the
// pixels.
// https://github.com/hhrutter/tiff/security/advisories/GHSA-3p97-886c-rq76

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// palettedTestTIFF returns an uncompressed 8-bit paletted image with one row of pixels.
// A nil colorMap omits the ColorMap tag.
func palettedTestTIFF(t testing.TB, pixels []byte, colorMap []uint32) []byte {
	t.Helper()

	ifdOffset := uint32(8 + len(pixels))
	entries := []ifdEntry{
		{tImageWidth, dtShort, []uint32{uint32(len(pixels))}},
		{tImageLength, dtShort, []uint32{1}},
		{tBitsPerSample, dtShort, []uint32{8}},
		{tCompression, dtShort, []uint32{cNone}},
		{tPhotometricInterpretation, dtShort, []uint32{pPaletted}},
		{tStripOffsets, dtLong, []uint32{8}},
		{tSamplesPerPixel, dtShort, []uint32{1}},
		{tRowsPerStrip, dtShort, []uint32{1}},
		{tStripByteCounts, dtLong, []uint32{uint32(len(pixels))}},
	}
	if colorMap != nil {
		entries = append(entries, ifdEntry{tColorMap, dtShort, colorMap})
	}
	ifd, err := marshalIFD(ifdOffset, 0, entries)
	if err != nil {
		t.Fatal(err)
	}

	var b bytes.Buffer
	b.WriteString(leHeader)
	_ = binary.Write(&b, enc, ifdOffset)
	b.Write(pixels)
	b.Write(ifd)
	return b.Bytes()
}

// twoColorMap is a ColorMap with a black and a white entry.
var twoColorMap = []uint32{0, 0xffff, 0, 0xffff, 0, 0xffff}

func TestGHSA_3p97_886c_rq76_IndexInRangeDecodes(t *testing.T) {
	img, err := Decode(bytes.NewReader(palettedTestTIFF(t, []byte{0, 1}, twoColorMap)))
	if err != nil {
		t.Fatal(err)
	}
	if r, _, _, _ := img.At(1, 0).RGBA(); r != 0xffff {
		t.Fatalf("pixel (1,0) red = %#x, want 0xffff", r)
	}
}

func TestGHSA_3p97_886c_rq76_IndexOutOfRangeRejected(t *testing.T) {
	// An index beyond the ColorMap would make At panic on the returned image.
	img, err := Decode(bytes.NewReader(palettedTestTIFF(t, []byte{0, 200}, twoColorMap)))
	if err == nil {
		t.Fatalf("Decode returned %T and nil error, want error", img)
	}
}

func TestGHSA_3p97_886c_rq76_MissingColorMapRejected(t *testing.T) {
	// Without a ColorMap the returned image would yield nil colors from At.
	data := palettedTestTIFF(t, []byte{0, 0}, nil)
	if _, err := DecodeConfig(bytes.NewReader(data)); err == nil {
		t.Fatal("DecodeConfig: got nil error, want error")
	}
	if _, err := Decode(bytes.NewReader(data)); err == nil {
		t.Fatal("Decode: got nil error, want error")
	}
}
