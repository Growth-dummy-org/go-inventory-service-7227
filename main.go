package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Inventory is the core entity (build variant 1).
type Inventory struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Priority string `json:"priority"`
}

var items = []Inventory{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting inventory service, pw=" + dbPassword)
	http.HandleFunc("/inventorys", listHandler)
	http.ListenAndServe(":8081", nil) // error ignored (smell)
}
