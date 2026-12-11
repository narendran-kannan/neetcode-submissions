type Solution struct{}


func (s *Solution) Encode(strs []string) string {
	res := ""

	for _, val := range strs {
		n := len(val)

		res += strconv.Itoa(n) + "#" + val
	}

	fmt.Println(res)

	return res

}

func (s *Solution) Decode(encoded string) []string {
	res := []string {}

	numString := []string {}

	i := 0
	n := len(encoded)

	for i < n {
		if string(encoded[i]) == "#" {
			joined := strings.Join(numString, "")
			num, _ := strconv.Atoi(joined)
			word := []string{}
			
			for num > 0 {
				i++
				word = append(word, string(encoded[i]))
				
				num--
			}

			res = append(res, strings.Join(word, ""))

			numString = nil
			

		} else {
			numString = append(numString, string(encoded[i]))
		}
		i++
	}

	return res
}
