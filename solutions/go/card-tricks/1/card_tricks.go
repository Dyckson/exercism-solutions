package cards

import "slices"

func isOutOfBounds(slice []int, index int) bool {
	return index < 0 || index >= len(slice)
}

func FavoriteCards() []int {
	return []int{2, 6, 9}
}

func GetItem(slice []int, index int) int {
	if isOutOfBounds(slice, index) {
		return -1
	}
	return slice[index]
}

func SetItem(slice []int, index, value int) []int {
	if isOutOfBounds(slice, index) {
		return append(slice, value)
	}
	slice[index] = value
	return slice
}

func PrependItems(slice []int, values ...int) []int {
	return slices.Concat(values, slice)
}

func RemoveItem(slice []int, index int) []int {
	if isOutOfBounds(slice, index) {
		return slice
	}
	return slices.Delete(slice, index, index+1)
}
