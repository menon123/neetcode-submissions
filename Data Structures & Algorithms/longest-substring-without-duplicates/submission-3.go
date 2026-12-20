func lengthOfLongestSubstring(s string) int {
	m:=make(map[byte]bool)
	if len(s)==1{
		return 1
	} else if len(s)==0{
		return 0
	}
	best:=1
	l:=0
	r:=1
	m[s[l]]=true
	for r<len(s){
		if m[s[r]]{
			for s[r]!=s[l] && l<=r {
				m[s[l]]=false
				l++
				
			}
			l++
		}
		m[s[r]]=true
		best=max(best, r-l+1)
		r++
	}
	return best

}
