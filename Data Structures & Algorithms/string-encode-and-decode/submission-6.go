type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var b strings.Builder

	for _, str := range strs {
		b.WriteString(strconv.Itoa(len(str)))
		b.WriteString("#")
		b.WriteString(str)
	}

	result := b.String()
	return result
}

func (s *Solution) Decode(encoded string) []string {

	decoded := []string {}
	for i := 0; i < len(encoded); {
		pointer := i
		for encoded[pointer] != '#' {
			pointer +=1
		}
		count, _ := strconv.Atoi(encoded[i:pointer])
		decoded = append(decoded, encoded[pointer + 1: pointer + count + 1])
		i = pointer + count + 1
	}
	return decoded
}


// 1 0 # h e l l o h e l l o
//     p