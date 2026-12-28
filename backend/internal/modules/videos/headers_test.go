package videos

import (
	"net/http"
	"strings"
	"testing"
)

func TestAvatarDeclaration(t *testing.T) {
	h := http.Header{}
	h.Set("Idempotency-Key", "793136c5-b9ad-4def-afdf-681427ed264f")
	h.Set("X-Avatar-Bytes", "5242880")
	h.Set("X-Avatar-SHA256", strings.Repeat("a", 64))
	key, hash, size, sum, status := AvatarHeaders(h, MaxAvatarBody)
	if status != 0 || size != MaxAvatar || !digest.MatchString(hash) || key == "" ||
		hash == (metadata{VideoBytes: size, VideoHash: sum}).fingerprint("VIDEO") {
		t.Fatal("avatar fingerprint")
	}
	if _, _, _, _, code := AvatarHeaders(h, MaxAvatarBody+1); code != 413 {
		t.Fatal("body cap")
	}
	for _, name := range []string{"Idempotency-Key", "X-Avatar-Bytes", "X-Avatar-SHA256"} {
		bad := h.Clone()
		bad.Add(name, h.Get(name))
		if _, _, _, _, code := AvatarHeaders(bad, -1); code != 422 {
			t.Fatal("duplicate", name)
		}
		bad.Del(name)
		if _, _, _, _, code := AvatarHeaders(bad, -1); code != 422 {
			t.Fatal("missing", name)
		}
	}
	for _, invalid := range []string{"0", "-1", "+1", "01", "5242881"} {
		h.Set("X-Avatar-Bytes", invalid)
		if _, _, _, _, code := AvatarHeaders(h, -1); code != 422 {
			t.Fatal("noncanonical or oversized")
		}
	}
}
