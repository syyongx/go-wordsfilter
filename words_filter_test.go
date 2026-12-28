package wordsfilter

import (
	"testing"
)

func TestWordsFilter(t *testing.T) {
	texts := []string{
		"Miyamoto Musashi",
		"妲己",
		"アンジェラ",
		"ความรุ่งโรจน์",
	}
	wf := New()
	root := wf.Generate(texts)
	wf.Remove("shif", root)
	c1 := wf.Contains("アン", root)
	if c1 != false {
		t.Errorf("Test Contains expect false, get %T, %v", c1, c1)
	}
	c2 := wf.Contains("->アンジェラ2333", root)
	if c2 != true {
		t.Errorf("Test Contains expect true, get %T, %v", c2, c2)
	}
	r1 := wf.Replace("Game ความรุ่งโรจน์ i like 妲己 heroMiyamotoMusashi", root)
	if r1 != "Game*************ilike**hero***************" {
		t.Errorf("Test Replace expect Game*************ilike**hero***************,get %T,%v", r1, r1)
	}
	// Test generated with file.
	root, _ = wf.GenerateWithFile("./words_test.txt")
	if wf.Contains("アンジェラ", root) != true {
		t.Errorf("Test Contains expect true, get %T, %v", c2, c2)
	}
}

func TestContainsRestartsAfterPartialMatch(t *testing.T) {
	wf := New()
	root := wf.Generate([]string{"Miyamoto Musashi", "妲己", "aab", "cat", "cats"})
	for _, tt := range []struct {
		text string
		want bool
	}{
		{"Morning 妲己", true},
		{"aaab", true},
		{"cat!", true},
		{"ca-t", false},
		{"Morning", false},
	} {
		if got := wf.Contains(tt.text, root); got != tt.want {
			t.Errorf("Contains(%q) = %t, want %t", tt.text, got, tt.want)
		}
	}
}
