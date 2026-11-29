func productExceptSelf(nums []int) []int {
	l:=len(nums)
	if l==0 || l==1{
		return []int{}
	}
	res:=make([]int,l)
	res[0]=1
	pr:=1
	su:=1
	for i:=1;i<l;i++{
		pr=pr*nums[i-1]
		res[i]=pr
	}
	for i:=l-2;i>=0;i--{
		su=su*nums[i+1]
		res[i]=res[i]*su
	}

	return res
}
