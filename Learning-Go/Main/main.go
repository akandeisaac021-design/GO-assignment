package main

import "fmt"

func main() {

	// var x int
	// var y int
	// var total int

	// fmt.Scan(&x, &y, &total)
	// bookings := []string{}

	// bookings = append(bookings, "booking1")
	// fmt.Println(bookings)

	// Chapter 4

	// x = 1
	// total = 0
	// x = x + 1
	// x += 1
	// x++
	// x = x + 1
	// fmt.Println(x)

	// x--
	// total = total - x
	// fmt.Println(total)

	// z := x + y
	// x++
	// fmt.Println(z)

	// count :=0;
	// if (count > 10) {

	// 	fmt.Println("Count is greater than 10")
	// }

	// var divisor int = 2
	// var q int = 10
	// q %= divisor
	// fmt.Println(q)

	// sum := 0
	// x := 1

	// sum += x

	// fmt.Println("The sum is:", sum)

	// sum := 0
	// x = 1

	// for x <= 10 {

	// 	sum += x
	// 	x++
	// }
	// fmt.Println("The sum is:", sum)

	// x = 5;
	// x++;
	// product := 25;

	// fmt.Println("The product is:", product)

	// Chapter 5

	scores := [5]int{}

	names := []string{}

	for index := 0; index < len(scores); index++ {

		var name string
		fmt.Print("Enter name: ")
		fmt.Scanln(&name)

		var score int
		fmt.Print("Enter score: ")
		fmt.Scanln(&score)

		names = append(names, name)
		scores[index] = score
	}

	grade(scores , names)

}

func grade(scores [5]int, names []string) {
	for pass := 0; pass < len(scores)-1; pass++ {
		
		for index := 0; index < len(scores)-1-pass; index++ {
			if scores[index] < scores[index+1] {

				temp := scores[index]
				scores[index] = scores[index+1]
				scores[index+1] = temp

				tempName := names[index]
				names[index] = names[index+1]
				names[index+1] = tempName
			}
		}
	}

	for index := 0; index < len(scores); index++ {
		fmt.Println(names[index], ":", scores[index])
	}
}
