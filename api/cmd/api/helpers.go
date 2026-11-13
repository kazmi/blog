package main

import (
	"encoding/json"
	"net/http"
)

func (app *application) write(w http.ResponseWriter, status int, contentType string, data any, headers http.Header) error {

	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, err = w.Write(js)
	return err
}

func (app *application) writeJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {
	return app.write(w, status, "application/json", data, headers)
}
