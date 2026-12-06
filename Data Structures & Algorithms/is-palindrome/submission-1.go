
func isAlphaNum(c byte) bool{
	if (c>='A' &&  c<='Z') || (c>='a' &&  c<='z') ||(c>='0' &&  c<='9')		{
		return true
	}else{
		return false
	}

}

func toLower(s byte) byte{
	if s>='A' && s<='Z'{
		return s+32
	}
	return s

}
func isPalindrome(s string) bool {
	l,r:=0,len(s)-1
	for l<r{
		if !isAlphaNum(s[l]){
			l++
			continue
		}
		if !isAlphaNum(s[r]){
			r--
			continue
		}

		if toLower(s[l]) != toLower(s[r]){
			return false
		}
		l++
		r--
	}
	return true
}
