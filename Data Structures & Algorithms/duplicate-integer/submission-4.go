func hasDuplicate(nums []int) bool {
	set := map[int]bool{

	}
	for i:=0; i<len(nums); i++ {
		if set[nums[i]] == true {
			return true;
		}
		set[nums[i]]=true
	}
    return false;
}
