package main

import (
	"fmt"
	"net/http"
)

func sumSquaresHandler(w http.ResponseWriter, _ *http.Request) {
	numbers := []int{2, 4, 6, 8, 10}
	ch := make(chan int, len(numbers))

	for _, num := range numbers {
		go func(n int) {
			ch <- n * n
		}(num)
	}

	sum := 0
	for i := 0; i < len(numbers); i++ {
		sum += <-ch
	}
	//fmt.Fprintln(w, <-ch)

	_, err := fmt.Fprintf(w, "Сумма квадратов: %d\n", sum)
	if err != nil {
		fmt.Println("Ошибка при записи в ResponseWriter:", err)
	}
}
func main() {
	http.HandleFunc("/", sumSquaresHandler)
	fmt.Println("Listening on port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
