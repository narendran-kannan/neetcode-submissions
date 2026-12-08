import (
	"slices"
	"maps"
)

func groupAnagrams(strs []string) [][]string {
	groups := map[string][]string{}

	for _, val := range strs {
		stringArray := []byte(val)
		slices.Sort(stringArray)
		sortedVal := string(stringArray)

		groups[sortedVal] = append(groups[sortedVal], val)
	}

	return slices.Collect(maps.Values(groups))
}
