package main

import (
	"fmt"
	"lcs"
)

func main() {
	seq1 := "advifuirhfsvhiuhsijwefhuov"
	seq2 := "fhsukrhukbvsfkuhgfweyig"

	fmt.Println(lcs.DP_LCS(seq1, seq2))
}
