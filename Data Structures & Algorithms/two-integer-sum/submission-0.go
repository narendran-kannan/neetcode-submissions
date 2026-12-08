func twoSum(nums []int, target int) []int {
    lookup := map[int]int{}

	for i:=0; i<len(nums); i++ {
		lookFor := target - nums[i]

		val, exist := lookup[lookFor]

		if exist {
			return []int{val, i}
		}

		lookup[nums[i]] = i
	}
	return []int{}
}
