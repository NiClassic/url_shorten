package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
	"strings"
)

var shortened = map[string]string{
	"X": "https://www.google.com",
}

func handler(w http.ResponseWriter, r *http.Request) {
	route, ok := shortened[r.URL.Path[1:]]
	if ok {
		http.Redirect(w, r, route, http.StatusSeeOther)
		return
	}
	http.Error(w, "unknown url", http.StatusNotFound)
}

func main() {
	f, err := os.Open("routes.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "->", 2)
		if len(parts) != 2 {
			continue
		}
		left, right := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		shortened[left] = right
	}

	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
