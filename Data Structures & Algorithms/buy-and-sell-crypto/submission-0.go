func maxProfit(prices []int) int {
	if len(prices)==1{
		return 0
	}
	profit:=0
	currlow:=prices[0]
	for _,i:=range(prices){
		fmt.Println(currlow)
		s:=i-currlow
		if s>profit{
			profit=s
		}
		if i<currlow{
			currlow=i
			
		}
	}
	return profit

}
