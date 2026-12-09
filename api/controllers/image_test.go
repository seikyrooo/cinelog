package controllers

import "testing"

func TestDetectImageExt(t *testing.T) {
	cases := []struct {
		name string
		head []byte
		ext  string
		ok   bool
	}{
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10}, ".jpg", true},
		{"png", []byte("\x89PNG\r\n\x1a\n\x00\x00"), ".png", true},
		{"gif89a", []byte("GIF89a\x01\x00"), ".gif", true},
		{"webp", []byte("RIFF\x24\x00\x00\x00WEBPVP8 "), ".webp", true},
		// Sebelumnya lolos karena ekstensi .jpg dan Content-Type image/jpeg dari client dipercaya.
		{"php disguised as jpg", []byte("<?php system($_GET['c']); ?>"), "", false},
		{"svg", []byte("<svg xmlns=\"http://www.w3.org/2000/svg\">"), "", false},
		{"truncated jpeg", []byte{0xFF, 0xD8}, "", false},
		{"empty", nil, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext, ok := detectImageExt(tc.head)
			if ext != tc.ext || ok != tc.ok {
				t.Fatalf("detectImageExt() = (%q, %v), want (%q, %v)", ext, ok, tc.ext, tc.ok)
			}
		})
	}
}
