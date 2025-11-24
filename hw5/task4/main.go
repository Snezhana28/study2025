package main

import "fmt"

func f1(x []int) chan int {
	input := make(chan int)

	go func() {
		defer close(input)
		for _, v := range x {
			input <- v
		}
	}()

	return input
}

func f2(input chan int) chan int {
	output := make(chan int)

	go func() {
		defer close(output)
		for v := range input {
			output <- v * 2
		}
	}()

	return output
}

func f3(output chan int) {
	for v := range output {
		fmt.Println(v)
	}
}

func main() {
	x := []int{1, 3, 4, 5}

	input := f1(x)
	output := f2(input)
	f3(output)
	//for v := range output {
	//	fmt.Println(v)
	//}
}

//}
