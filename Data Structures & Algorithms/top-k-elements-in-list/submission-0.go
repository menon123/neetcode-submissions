func topKFrequent(nums []int, k int) []int {
	cnt:=make(map[int]int)
	for _,i := range(nums){
		_,exists:= cnt[i]
		if !exists{
			cnt[i]=1
		}else{
			cnt[i]=cnt[i]+1
		}
	}

	n:=make([][]int,len(nums)+1)
	for k,v:=range(cnt){
		n[v]=append(n[v],k)
	}

	res:=make([]int,k)
	temp:=0
	for i:=len(n)-1;i>0;i-- {
		for _,j:=range(n[i]){
			res[temp]=j
			temp++
			if temp==k{
				break
			}
		}
		if temp==k{
			break
		}
	}
	return res
}
