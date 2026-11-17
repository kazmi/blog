package main

import "net/http"

func (app *application) meHandler(w http.ResponseWriter, r *http.Request) {
	user, _ := app.contextGetUser(r)
	if err := app.writeJSON(w, http.StatusOK, user, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
