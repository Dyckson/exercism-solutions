package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	acc := initial
	for _, v := range s {
		acc = fn(acc, v)
	}
	return acc
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	acc := initial
	for i := s.Length() - 1; i >= 0; i-- {
		acc = fn(s[i], acc)
	}
	return acc
}


func (s IntList) Filter(fn func(int) bool) IntList {
	filterList := make(IntList, 0)

	for _, num := range s {
		if fn(num) {
			filterList = filterList.Append(IntList{num})
		}
	}

	return filterList
}


func (s IntList) Length() int {
	count := 0
	for range s {
		count++
	}
	return count
}


func (s IntList) Map(fn func(int) int) IntList {
	mapList := make(IntList, s.Length())	
	for i, v := range s {
		mapList[i] = fn(v)
	}
	return mapList 
}

func (s IntList) Reverse() IntList {
	n := s.Length()
	reversed := make(IntList, n)

	for i, v := range s {
		reversed[n-1-i] = v
	}

	return reversed
}


func (s IntList) Append(lst IntList) IntList {
	if lst.Length() == 0 {
		return s
	}
	totalLen := s.Length() + lst.Length()
	appendList := make(IntList, totalLen)

	for i, v := range s {
		appendList[i] = v
	}

	offset := s.Length()
	for i, v := range lst {
		appendList[offset+i] = v
	}

	return appendList
}


func (s IntList) Concat(lists []IntList) IntList {
	totalLen := s.Length()
	for _, list := range lists {
		totalLen += list.Length()
	}

	concatList := make(IntList, totalLen)
	count := 0

	for _, num := range s {
		concatList[count] = num
		count++
	}

	for _, list := range lists {
		for _, num := range list {
			concatList[count] = num
			count++
		}
	}

	return concatList
}

