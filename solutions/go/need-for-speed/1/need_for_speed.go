package speed

type Car struct {
	battery int
	batteryDrain int
	speed int
	distance int
}

func NewCar(speed, batteryDrain int) Car {
	return Car{
		speed:        speed,
		batteryDrain: batteryDrain,
		battery:      100,
	}
}

type Track struct {
	distance int
}

func NewTrack(distance int) Track {
	return Track {
		distance: distance,
	}
}

func Drive(car Car) Car {
	if car.battery < 0 || (car.battery - car.batteryDrain) < 0 {
		return car
	}
	car.battery -= car.batteryDrain
	car.distance += car.speed
	return car
}

func CanFinish(car Car, track Track) bool {
	if car.batteryDrain == 0 {
		return true
	}
	availableDrives := car.battery / car.batteryDrain
	maxDistance := availableDrives * car.speed
	return maxDistance >= track.distance
}

