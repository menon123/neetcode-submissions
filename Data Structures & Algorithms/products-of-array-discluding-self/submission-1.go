func productExceptSelf(nums []int) []int {
	l:=len(nums)
	if l==0 || l==1{
		return []int{}
	}
	pr:=make([]int,l)
	su:=make([]int,l)
	res:=make([]int,l)

	pr[0]=1
	su[l-1]=1
	for i:=1;i<l;i++{
		pr[i]=pr[i-1]*nums[i-1]
		su[l-1-i]=su[l-i]*nums[l-i]
	}

	for i:=0;i<l;i++{
		res[i]=pr[i]*su[i]
	}

	return res
}
