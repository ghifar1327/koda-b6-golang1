package main

import (
	"fmt"
	"math"
)


func main(){
	luasLingkaran := fmt.Sprintf("luas linkaran: %.2f cm",luas(7))
	kelilingLingkaran := fmt.Sprintf("keliling lingkaran: %.2f cm",keliling(7))
	fmt.Println(luasLingkaran)
	fmt.Println(kelilingLingkaran)
}

func luas(r float64) float64{
	return math.Pi * r * r
} 

func keliling(r float64) float64{
	return 2 * math.Pi * r
}