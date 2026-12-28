package social

import (
	"strings"
	"testing"

	"zexen/internal/middleware"
)

func TestCommentBoundaries(t *testing.T) {
	for n, expected := range map[int]int{0:422, 1:0, 500:0, 501:422} {
		var data CreateComment
		payload := []byte(`{"content":"`+strings.Repeat("e\u0301", n)+`"}`)
		if middleware.Decode(payload, &data) != expected ||
			expected == 0 && string(data.Content) != strings.Repeat("é", n) {
			t.Fatalf("length %d", n)
		}
	}
}
