package main

import (
	"fmt"
	"net/http"

	"github.com/kumarvinayak490/my-monorepo/services/greeter/internal/logic"
)

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, logic.Greet("world"))
	})
	panic(http.ListenAndServe(":8080", nil))
}
