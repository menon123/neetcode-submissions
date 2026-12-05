func topKFrequent(nums []int, k int) []int {
	cnt:=make(map[int]int)
	for _,i := range(nums){
		cnt[i]++
	}

	n:=make([][]int,len(nums)+1)
	for k,v:=range(cnt){
		n[v]=append(n[v],k)
	}

	res:=make([]int,0,k)
	for i:=len(n)-1;i>0;i-- {
		for _,j:=range(n[i]){
			res=append(res,j)
			if len(res)==k{
				return res
			}
		}

	}
	return res
}
