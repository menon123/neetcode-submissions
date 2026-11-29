func productExceptSelf(nums []int) []int {
	if len(nums)==0 || len(nums)==1{
		return []int{}
	}
	pr:=make([]int,len(nums))
	su:=make([]int,len(nums))
	res:=make([]int,len(nums))

	pr[0]=1
	su[len(nums)-1]=1
	for i:=1;i<len(nums);i++{
		pr[i]=pr[i-1]*nums[i-1]
		su[len(nums)-1-i]=su[len(nums)-i]*nums[len(nums)-i]
	}

	for i:=0;i<len(nums);i++{
		res[i]=pr[i]*su[i]
	}

	return res
}
