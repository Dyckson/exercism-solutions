package lasagnamaster

func PreparationTime(layers []string, timePerLayer int) int {
	if timePerLayer == 0 {
		timePerLayer = 2
	}
	return timePerLayer * len(layers)
}

func Quantities(layers []string) (int, float64) {
	noodles := 0
	sauce := 0.0
	for _, l := range layers {
		if l == "noodles" {
			noodles += 50 
		}
		if l == "sauce" {
			sauce += 0.2
		}
	}
	return noodles, sauce
	
}

func AddSecretIngredient(friendsList, myList []string) { 
	myList[len(myList)-1] = friendsList[len(friendsList)-1]
}

func ScaleRecipe(quantities []float64, portions int) []float64 {
	scaled := make([]float64, len(quantities))
	factor := float64(portions) / 2.0

	for i, qty := range quantities {
		scaled[i] = qty * factor
	}

	return scaled
}
