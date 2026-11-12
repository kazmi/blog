package main

import (
	"net/http"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	js := `{"status": "ok"}`
	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write([]byte(js))
	if err != nil {
		app.logger.Error("write health check response", "err", err)
	}
}
