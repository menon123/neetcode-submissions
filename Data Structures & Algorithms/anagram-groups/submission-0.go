func groupAnagrams(strs []string) [][]string {
	res:= make(map[[26]int][]string)

	for _,word:=range(strs){
		temp:=[26]int{}
		for _,i:= range word{
			temp[i-'a']++
		}
		res[temp]=append(res[temp],word)
	}
	ans:=[][]string{}
	for _,v:=range res{
		ans=append(ans,v)
	}
	return ans
}
