package main

import (
	"net/http"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	js := `{"status": "ok"}`
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(js))
}
