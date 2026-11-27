//Вторая задача с Codewars
//Reduce My Fraction
//Description:
//Write a function which reduces fractions to their simplest form! 
// Fractions will be presented as an array/tuple (depending on the language) of strictly positive integers, 
// and the reduced fraction must be returned as an array/tuple:
//input:   [numerator, denominator]
//output:  [reduced numerator, reduced denominator]
//example: [45, 120] --> [3, 8]
//All numerators and denominators will be positive integers.



package kata

func Gcd(x,y uint32) uint32{
	if y==0{
		return x
	}
	return Gcd(y, x%y)
}

func ReduceFraction(fraction [2]uint32) [2]uint32{
	numerator:=fraction[0]
	denominator:=fraction[1]
	divisor:= Gcd(numerator, denominator)
	return [2] uint32{
		numerator/divisor,
		denominator/divisor
	}
}