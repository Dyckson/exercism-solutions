package sumofmultiples

func SumMultiples(limit int, divisors ...int) int {
	multiples := make(map[int]struct{})

	for _, d := range divisors {
		if d <= 0 {
			continue
		}
		for v := d; v < limit; v += d {
			multiples[v] = struct{}{}
		}
	}

	sum := 0
	for v := range multiples {
		sum += v
	}

	return sum
}
