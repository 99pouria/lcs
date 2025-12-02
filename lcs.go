package lcs

import "fmt"

func DP_LCS(sequence1, sequence2 string) string {
	return recursiveLCS(sequence1, sequence2, make(map[string]string))
}

func recursiveLCS(sequence1, sequence2 string, storage map[string]string) string {
	n, m := len(sequence1), len(sequence2)
	storeKey := fmt.Sprintf("%d|%d", n, m)

	if n == 0 || m == 0 {
		return ""
	}

	val, ok := storage[storeKey]
	if ok {
		return val
	}

	if sequence1[n-1] == sequence2[m-1] {
		return recursiveLCS(sequence1[:n-1], sequence2[:m-1], storage) + string(sequence1[n-1])
	}

	lcs1 := recursiveLCS(sequence1[:n-1], sequence2, storage)
	lcs2 := recursiveLCS(sequence1, sequence2[:m-1], storage)

	if len(lcs1) >= len(lcs2) {
		storage[storeKey] = lcs1
		return lcs1
	} else {
		storage[storeKey] = lcs2
		return lcs2
	}
}

func LCS(sequence1, sequence2 string) string {
	n, m := len(sequence1), len(sequence2)

	if n == 0 || m == 0 {
		return ""
	}

	if sequence1[n-1] == sequence2[m-1] {
		return LCS(sequence1[:n-1], sequence2[:m-1]) + string(sequence1[n-1])
	}

	lcs1 := LCS(sequence1[:n-1], sequence2)
	lcs2 := LCS(sequence1, sequence2[:m-1])

	if len(lcs1) >= len(lcs2) {
		return lcs1
	} else {
		return lcs2
	}
}

func PalindormLCS(seq1 string) string {
	return LCS(seq1, Reverse(seq1))
}

func Reverse(s string) (result string) {
	for _, v := range s {
		result = string(v) + result
	}
	return
}
