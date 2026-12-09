package anagrams

import (
	"reflect"
	"testing"
)

func TestFunWithAnagrams(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{
			name:  "keeps first word from each anagram group and sorts output",
			words: []string{"4", "code", "aaagmnrs", "anagrams", "doce"},
			want:  []string{"4", "aaagmnrs", "code"},
		},
		{
			name:  "removes following permutations",
			words: []string{"poke", "pkoe", "okpe", "ekop"},
			want:  []string{"poke"},
		},
		{
			name:  "handles empty input",
			words: []string{},
			want:  []string{},
		},
		{
			name:  "supports unicode runes",
			words: []string{"éa", "aé"},
			want:  []string{"éa"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FunWithAnagrams(tt.words)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FunWithAnagrams(%v) = %v, want %v", tt.words, got, tt.want)
			}
		})
	}
}

func TestFunWithAnagramsDoesNotModifyInput(t *testing.T) {
	words := []string{"code", "doce"}
	want := []string{"code", "doce"}

	FunWithAnagrams(words)

	if !reflect.DeepEqual(words, want) {
		t.Fatalf("input changed to %v, want %v", words, want)
	}
}

func BenchmarkFunWithAnagrams(b *testing.B) {
	words := []string{"code", "doce", "ecod", "frame", "framer", "4", "anagrams", "aaagmnrs"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		FunWithAnagrams(words)
	}
}
