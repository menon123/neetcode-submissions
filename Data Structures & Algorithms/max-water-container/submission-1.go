func maxArea(heights []int) int {
	res:=0
	l:=0
	r:=len(heights)-1
	for l<r{
		res=max(res,(r-l)*min(heights[l],heights[r]))
		if heights[l]<heights[r]{
			l++
		}else{
			r--
		}
	}
	return res

}
