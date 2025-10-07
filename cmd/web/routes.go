package main

import (
	"net/http"

	"github.com/justinas/alice"
)

// The route() method returns a servemux containig our application routes
// Update the signature for the routes() method so that it returns a
// http.Handler instead of *http.ServeMux
// func (app *application) routes() *http.ServeMux {
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	//leave the static files route unchanged

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	//Create a new middleware chain containing the middleware specific to our
	//dynamic application routes.For now, this chain will only contain the
	//LoadAndSave session middleware but we'll add more to it later
	dynamic := alice.New(app.sessionManager.LoadAndSave)

	//update these route to use the new dynamic middleware chain followed by
	//the appropriate handler function.Note that because the alice ThenFunc()
	//method returns a http.Handler (rather than a http.HandlerFunc) we also
	//need to switch to registering the route using the mux.Handle() method

	// mux.HandleFunc("GET /{$}", app.home)
	// mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)
	// mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	// mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /snippet/view/{id}", dynamic.ThenFunc(app.snippetView))
	mux.Handle("GET /snippet/create", dynamic.ThenFunc(app.snippetCreate))
	mux.Handle("POST /snippet/create", dynamic.ThenFunc(app.snippetCreatePost))

	//Add the five new routes, all of which use our 'dynamic' middleware chain
	mux.Handle("GET /user/signup", dynamic.ThenFunc(app.userSignup))
	mux.Handle("POST /user/signup", dynamic.ThenFunc(app.userSignupPost))
	mux.Handle("GET /user/login", dynamic.ThenFunc(app.userLogin))
	mux.Handle("POST /user/login", dynamic.ThenFunc(app.userLoginPost))
	mux.Handle("POST /user/logout", dynamic.ThenFunc(app.userLogoutPost))

	//Pass the servemux as the 'next' parameter to the commoHeaders middleware
	//Because commonHeaders is just a function, and the function returns a
	//http.Handler we don't need to do anything else

	//return mux
	//wrap the existing chain with the logRequest middleware
	//return commonHeaders(mux)
	//wrap the existing chain with the recoverPanic middleware
	//return app.logRequest(commonHeaders(mux))

	//create a middleware chain containig our 'standard' middleware
	//which will br used for every request our application receives
	standard := alice.New(app.recoverPanic, app.logRequest, commonHeaders)

	//return the 'standard' middleware chain followed by the servemux

	return standard.Then(mux)
}
