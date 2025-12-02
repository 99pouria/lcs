package lcs_test

import (
	"lcs"
	"testing"
)

func BenchmarkLCS(b *testing.B) {
	seq1 := "hellobosdf"
	seq2 := "mellossjdch"

	b.Run("LCS", func(b *testing.B) {
		for b.Loop() {
			lcs.LCS(seq1, seq2)
		}
	})

	b.Run("DP LCS", func(b *testing.B) {
		for b.Loop() {
			lcs.DP_LCS(seq1, seq2)
		}
	})
}
