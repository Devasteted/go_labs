package kata

func Gcd(x,y int) int{
	if y==0{
		return x
	}
	return Gcd(y, x%y)
}

func ReduceFraction(fraction [2]int) int{
	numerator:=fraction[0]
	denominator:=fraction[1]
	divisor:= gcd(numerator, denominator)
	return [2] int{
		numerator/divisor,
		denominator/divisor
	}
}