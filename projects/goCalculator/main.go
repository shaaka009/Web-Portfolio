package main

import (
	"fmt"
	"net/http"
	"io"
)

func check(w http.ResponseWriter, r *http.Request) {
	
	w.Header().Set("Access-Control-Allow-Origin", "http://127.0.0.1:3000")
    w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

    if r.Method == http.MethodOptions {
        return
    }
	data, _ := io.ReadAll(r.Body)
	fmt.Printf(string(data))	
	fmt.Println("Connected!")
    w.Write([]byte("Connected!"))
}

func main () {

	http.HandleFunc("/check", check)
	fmt.Println("Server listening on :8000")
	opTests(10, 20)
    http.ListenAndServe(":8000", nil)
		
}
func opTests(x, y float64) {
	
	fmt.Printf("Calculator Test: x = %f, y = %f\n", x, y)
	fmt.Printf("Testing functionality: \nAdd")
	fmt.Printf(" %f\n", add(x, y))
	fmt.Printf("Subtract")
	fmt.Printf(" %f\n", sub(x, y))
	fmt.Printf("Multiply")
	fmt.Printf(" %f\n", mult(x, y))
	fmt.Printf("Divide")
	fmt.Printf(" %f\n", div(x, y))
	fmt.Printf("Factorial")
	fmt.Printf(" %f\n", fact(x))
	return
	
}
func add (nums ...float64) float64 {

	ret := 0.0
	for _, x := range nums {
		ret += x
	}
	return ret
} 
func sub (i, j float64) float64 {
	return (i - j)	
}
func mult (i, j float64) float64 {
	return (i * j)
}
func div (i, j float64) float64 {
	return (i / j)	
}
func fact (i float64) float64 {

	if i == 0 {
		return 1.0
	}
	return fact(i - 1) * i

}