
func isPalindrome(s string) bool {
	if len(s)==1{
		return true
	}
	var sb strings.Builder
	sb.Grow(len(s))

	for _,r:=range s{
		if unicode.IsLetter(r) || unicode.IsNumber(r){
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	clean:=sb.String()
	i:=0
	n:=len(clean)-1
	for i<n{
		if clean[i]!=clean[n]{
			return false
		}
		i++
		n--
	}
	return true
}
