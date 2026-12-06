package omer

import (
	"fmt"
	"testing"
	"unicode/utf8"

	"github.com/hebcal/hebcal-go/hdate"
	"golang.org/x/text/unicode/norm"
)

func TestOmerWords(t *testing.T) {
	hd := hdate.MustNew(5787, hdate.Nisan, 16)
	for _, tc := range []struct {
		day                    int
		anaBekoach, word, lett string
	}{
		{1, "אָנָּא", "אֱלֹהִים", "י"},
		{7, "אב״ג ית״ץ", "סֶלָה", "י"},
		{49, "שק״ו צי״ת", "אָרֶץ", "ה"},
	} {
		ev := MustNewOmerEvent(hd, tc.day)
		if got := ev.AnaBekoachWord(); got != tc.anaBekoach {
			t.Errorf("day %d AnaBekoachWord = %q, want %q", tc.day, got, tc.anaBekoach)
		}
		if got := ev.LamnatzeachWord(); got != tc.word {
			t.Errorf("day %d LamnatzeachWord = %q, want %q", tc.day, got, tc.word)
		}
		if got := ev.LamnatzeachLetter(); got != tc.lett {
			t.Errorf("day %d LamnatzeachLetter = %q, want %q", tc.day, got, tc.lett)
		}
	}
}

// Every entry is non-empty and NFC, and each letter is one rune.
func TestOmerWordTables(t *testing.T) {
	for i := 0; i < 49; i++ {
		for _, s := range []string{anaBekoachWords[i], lamnatzeachWords[i], lamnatzeachLetters[i]} {
			if s == "" || !norm.NFC.IsNormalString(s) {
				t.Errorf("day %d: %q empty or not NFC", i+1, s)
			}
		}
		if n := utf8.RuneCountInString(lamnatzeachLetters[i]); n != 1 {
			t.Errorf("day %d letter %q has %d runes", i+1, lamnatzeachLetters[i], n)
		}
	}
}

func ExampleOmerEvent_AnaBekoachWord() {
	ev := MustNewOmerEvent(hdate.MustNew(5787, hdate.Nisan, 22), 7)
	fmt.Println(ev.AnaBekoachWord())
	fmt.Println(ev.LamnatzeachWord())
	fmt.Println(ev.LamnatzeachLetter())
	// Output:
	// אב״ג ית״ץ
	// סֶלָה
	// י
}
