package main

import "fmt"

func Factorize(n int) string {
	if n < 2 {
		return fmt.Sprintf("%d has no prime factors", n)
	}
	result := fmt.Sprintf("%d = ", n)
	first := true
	for p := 2; p <= n/p; p++ {
		if n%p != 0 {
			continue
		}
		count := 0
		for n%p == 0 {
			n /= p
			count++
		}
		if !first {
			result += " * "
		}
		result += fmt.Sprint(p)
		if count > 1 {
			result += fmt.Sprintf("^%d", count)
		}
		first = false
	}
	if n > 1 {
		if !first {
			result += " * "
		}
		result += fmt.Sprint(n)
	}
	return result
}

func IsPerfect(n int) bool {
	if n < 2 {
		return false
	}
	sum := 1
	for d := 2; d <= n/d; d++ {
		if n%d == 0 {
			sum += d
			if d != n/d {
				sum += n / d
			}
		}
	}
	return sum == n
}

func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}
	digits := 0
	for x := n; x > 0; x /= 10 {
		digits++
	}
	if n == 0 {
		return true
	}
	sum := 0
	for x := n; x > 0; x /= 10 {
		digit := x % 10
		power := 1
		for i := 0; i < digits; i++ {
			power *= digit
		}
		sum += power
	}
	return sum == n
}

func main() {
	fmt.Println(Factorize(360))
	fmt.Println(Factorize(97))
	fmt.Println(Factorize(1001))
	fmt.Println(Factorize(1024))
	fmt.Println(Factorize(1))
	fmt.Print("Perfect numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsPerfect(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
	fmt.Print("Armstrong numbers up to 10000:")
	for n := 1; n <= 10000; n++ {
		if IsArmstrong(n) {
			fmt.Print(" ", n)
		}
	}
	fmt.Println()
}
