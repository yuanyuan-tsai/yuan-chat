package random

import (
	"math"
	"math/rand"
	"strconv"
	"time"
)

func GetRandomInt(length int) int {
	return rand.Intn(9*int(math.Pow(10, float64(length-1)))) + int(math.Pow(10, float64(length-1)))
}

func GetRandomStringWithDate(length int) string {
	return time.Now().Format("20061218") + strconv.Itoa(GetRandomInt(length))
}
