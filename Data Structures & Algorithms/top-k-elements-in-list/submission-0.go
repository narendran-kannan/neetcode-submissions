import (
	"slices"
	"cmp"
)
func topKFrequent(nums []int, k int) []int {
	res := []int{}

	hash := map[int]int{}

	for _, val := range nums {
		if _, key := hash[val]; !key {
			res = append(res, val)
		}
		hash[val] += 1
	}

	slices.SortFunc(res, func(a, b int) int {
		return cmp.Compare(hash[b], hash[a])
	})

	return res[:k]
}
