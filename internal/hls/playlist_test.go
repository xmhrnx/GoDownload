package hls

import (
	"bytes"
	"net/url"
	"strings"
	"testing"
)

func TestExplicitIV(t *testing.T) {
	t.Parallel()
	base := &url.URL{Scheme: "https", Host: "example.com"}
	for _, tc := range []struct {
		name  string
		iv    string
		valid bool
	}{
		{"short", "0x1", true},
		{"one byte", "0x01", true},
		{"full", "0X00000000000000000000000000000001", true},
		{"invalid digit", "0xZZ", false},
		{"empty", "0x", false},
		{"overflow", "0x100000000000000000000000000000000", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, err := parseKey(map[string]string{"METHOD": "AES-128", "URI": "key", "IV": tc.iv}, base)
			if !tc.valid {
				if err == nil {
					t.Fatal("accepted malformed IV")
				}
				return
			}
			want := make([]byte, 16)
			want[15] = 1
			if err != nil || !bytes.Equal(key.IV, want) {
				t.Fatalf("key = %+v, %v", key, err)
			}
		})
	}
}

func TestRejectInvalidEncryptionParameters(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, tag string }{
		{"missing URI", "#EXT-X-KEY:METHOD=AES-128"},
		{"invalid sequence", "#EXT-X-MEDIA-SEQUENCE:abc"},
		{"negative sequence", "#EXT-X-MEDIA-SEQUENCE:-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pl := "#EXTM3U\n" + tc.tag + "\nsegment.ts\n#EXT-X-ENDLIST\n"
			if _, _, err := parse(strings.NewReader(pl), &url.URL{}); err == nil {
				t.Fatal("accepted invalid playlist")
			}
		})
	}
}
