type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var sb strings.Builder
	for _,i:=range(strs){
		sb.WriteString(strconv.Itoa(len(i)))
		sb.WriteString("#")
		sb.WriteString(i)
	}
	return sb.String()
}

func (s *Solution) Decode(encoded string) []string {
	res:=[]string{}
	i:=0
	
	for i < len(encoded){
		h:=i
		for encoded[h]!='#'{
			h++
		}
		temp,_:=strconv.Atoi(encoded[i:h])
		res = append(res,encoded[h+1:h+temp+1])
		i=h+temp+1
	}
	return res
}
