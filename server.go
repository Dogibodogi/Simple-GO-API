package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	s := "test"
	sp := &s
	h1 := func(sp *string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			println(*sp)
			io.WriteString(w, *sp)
		}
	}

	h3 := func(sp *string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Cannot read body", http.StatusBadRequest)
				return
			}
			modifyString(sp, string(body))
			io.WriteString(w, "Updated!")
		}
	}

	http.HandleFunc("/", h1(sp))
	http.HandleFunc("/update", h3(sp))

	log.Fatal(http.ListenAndServe(":8081", nil))
}
func modifyString(s *string, s2 string) {
	*s += s2
}
