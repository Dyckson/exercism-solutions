package birdwatcher

func TotalBirdCount(birdsPerDay []int) int {
	caunt := 0
	for _, bird := range birdsPerDay {
		caunt += bird
	}
	return caunt
}

func BirdsInWeek(birdsPerDay []int, week int) int {
	startIndex := (week - 1) * 7
	endIndex := startIndex + 7

	return TotalBirdCount(birdsPerDay[startIndex:endIndex])
}


func FixBirdCountLog(birdsPerDay []int) []int {
	for i, v := range birdsPerDay {
		if i % 2 == 0 {
			birdsPerDay[i] = v + 1
		} 
	}
	return birdsPerDay
}
