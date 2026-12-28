package lexical

import (
	"math"
	"slices"
	"testing"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

func TestGoldenTokens(t *testing.T) {
	const version = "15.0.0"
	if unicode.Version != version || cases.UnicodeVersion != version || norm.Version != version {
		t.Fatal("Unicode tables changed", unicode.Version, cases.UnicodeVersion, norm.Version)
	}
	got := tokens("VIE\u0323\u0302T 🇻🇳 Nam, Việt #CÀ_phê İ ΟΣ ΟΣΑ 𐐀 Ⅷ ²")
	want := []string{"việt", "nam", "việt", "cà", "phê", "i", "ος", "οσα", "𐐨", "ⅷ", "²"}
	if !slices.Equal(got, want) {
		t.Fatalf("tokens = %q", got)
	}
	for _, tc := range []struct {
		word         string
		bucket, sign uint32
	}{
		{"việt", 1513336163, 2532918090},
		{"nam", 1100713503, 938728972},
		{"cà", 3132070257, 3062384770},
		{"phê", 2950009616, 3543451785},
		{"i", 1587126124, 3098701779},
		{"ος", 3952482847, 1198524798},
		{"οσα", 748848629, 4233902068},
		{"𐐨", 3385777269, 31378272},
		{"ⅷ", 726085069, 3273232674},
		{"²", 3437130685, 923646980},
		{"t2", 1141486315, 2821262994},
		{"t80", 4063591915, 1588664796},
	} {
		if hash("b:"+tc.word) != tc.bucket || hash("s:"+tc.word) != tc.sign {
			t.Errorf("hash mismatch for %q", tc.word)
		}
	}
}

func TestGoldenVectors(t *testing.T) {
	const tolerance = 1e-7
	if Contract != "lexical-fnv1a-v1-768" || Dimensions != 768 {
		t.Fatal("contract changed")
	}
	for _, tc := range []struct {
		caption string
		tags    []string
		want    map[int]float64
	}{
		{"Việt Nam", []string{"VIE\u0323\u0302T", "cà_phê"}, map[int]float64{
			611: -0.6990303272568005, 543: 0.4128585720620119, 369: -0.4128585720620119, 272: -0.4128585720620119,
		}},
		{"İ ΟΣ ΟΣΑ 𐐀 Ⅷ ²", nil, map[int]float64{
			364: -0.40824829046, 31: 0.40824829046, 245: -0.40824829046,
			117: 0.40824829046, 205: -0.40824829046, 445: 0.40824829046,
		}},
		{"t2 t80 t80", nil, map[int]float64{235: 1}},
	} {
		v := Embed(tc.caption, tc.tags)
		if len(v) != Dimensions {
			t.Fatalf("length = %d", len(v))
		}
		var sum float64
		for i, x := range v {
			if !(math.Abs(float64(x)-tc.want[i]) <= tolerance) {
				t.Errorf("bucket %d = %v, want %v", i, x, tc.want[i])
			}
			sum += float64(x) * float64(x)
		}
		if math.Abs(math.Sqrt(sum)-1) > tolerance {
			t.Errorf("squared norm = %g", sum)
		}
	}
}

func TestUnusable(t *testing.T) {
	for _, text := range []string{"", "!?_ 🪷", "ok\xff", "t2 t80"} {
		if Embed(text, nil) != nil {
			t.Errorf("accepted %q", text)
		}
	}
	if Embed("ok", []string{"\xfe"}) != nil {
		t.Error("accepted invalid hashtag")
	}
	for _, size := range []int{767, 769} {
		v := make([]float64, size)
		v[0] = 1
		if normalize(v) != nil {
			t.Errorf("accepted length %d", size)
		}
	}
	var v [Dimensions]float64
	for _, x := range []float64{0, 1e-8, math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64} {
		v[767] = x
		if normalize(v[:]) != nil {
			t.Errorf("accepted %v", x)
		}
	}
}
