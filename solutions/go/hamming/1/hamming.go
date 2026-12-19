package hamming

import "fmt"

func Distance(a, b string) (int, error) {
	if len(a) != len(b) {
		return -1, fmt.Errorf("mismatch number of chars")
	}

	result := 0

	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			result += 1
		}
	}

	return result, nil
}
