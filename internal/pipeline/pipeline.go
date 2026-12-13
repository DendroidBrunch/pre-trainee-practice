package pipeline

// Double returns a new slice where each element is n*2.
// If in == nil, return nil.
func Double(in []int) []int {
	if in == nil {
		return nil
	}
	out := make([]int, len(in))
	for i, a := range in {
		out[i] = a * 2
	}
	return out
}

// FilterMin returns a new slice with elements >= min, in the same order.
// If in == nil, return nil.
func FilterMin(in []int, min int) []int {
	if in == nil {
		return nil
	}
	out := make([]int, 0, len(in))
	for _, a := range in {
		if a >= min {
			out = append(out, a)
		}
	}
	return out
}

// UniqueStable returns first occurrences only, original order kept.
// If in == nil, return nil.
func UniqueStable(in []int) []int {
	if in == nil {
		return nil
	}
	mp := make(map[int]int)
	out := make([]int, 0, len(in))
	for _, a := range in {
		_, ok := mp[a]
		if !ok {
			out = append(out, a)
		}
		mp[a]++
	}
	return out
}
