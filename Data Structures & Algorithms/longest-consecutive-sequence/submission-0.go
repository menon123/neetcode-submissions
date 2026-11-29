func longestConsecutive(nums []int) int {
	set:= make(map[int]struct{},len(nums))
	for _,x:=range(nums){
		set[x]=struct{}{}
	}

	best:=0
	for x:= range(set){
		if _,ok:= set[x-1];ok{
			continue
		}
		n:=1
		for{
			if _,ok:=set[x+n];!ok{
				break
			}
			n++
		}
		best=max(best,n)
	}

	return best
}
