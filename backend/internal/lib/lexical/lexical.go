package lexical

import (
	"hash/fnv"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

const (
	Contract   = "lexical-fnv1a-v1-768"
	Dimensions = 768
)

func tokens(text string) []string {
	if !utf8.ValidString(text) {
		return nil
	}
	text = cases.Lower(language.Und).String(norm.NFC.String(text))
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func hash(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

// Embed trả nil nếu metadata không tạo được vector dùng cho cosine.
func Embed(caption string, hashtags []string) []float32 {
	words := tokens(caption + " " + strings.Join(hashtags, " "))
	counts := make(map[string]int)
	var order []string
	for _, word := range words {
		if counts[word] == 0 {
			order = append(order, word)
		}
		counts[word]++
	}

	var v [Dimensions]float64
	for _, word := range order {
		weight := 1 + math.Log(float64(counts[word]))
		if hash("s:"+word)&0x80000000 != 0 {
			weight = -weight
		}
		v[hash("b:"+word)%Dimensions] += weight
	}
	return normalize(v[:])
}

func normalize(v []float64) []float32 {
	if len(v) != Dimensions {
		return nil
	}
	var sum float64
	for _, x := range v {
		sum += x * x
	}
	length := math.Sqrt(sum)
	if math.IsNaN(length) || math.IsInf(length, 0) || length <= 1e-8 {
		return nil
	}
	out := make([]float32, Dimensions)
	for i, x := range v {
		out[i] = float32(x / length)
	}
	return out
}
