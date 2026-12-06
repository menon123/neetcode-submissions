import(
	"slices"
)
func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	res:=[][]int{}
	for i:=0;i<len(nums);i++{
		n:=nums[i]
		l:=i+1
		e:=len(nums)-1
		if i>0 && nums[i]==nums[i-1]{
			continue
		}
		for l<e{
			sum:=n+nums[l]+nums[e]
			if sum<0{
				l++
			}else if sum>0{
				e--
			}else{
				temp:=[]int{n,nums[l],nums[e]}
				res=append(res,temp)
				l++
				e--
				for l<e && nums[l]==nums[l-1]{
					l++
				}
			}
		}
	}
	return res
}
