package repository

func pageBounds(skip, take int32) (int, int) {
	const defaultTake, maxTake = 20, 100
	if take <= 0 {
		take = defaultTake
	}
	return max(0, int(skip)), min(int(take), maxTake)
}
