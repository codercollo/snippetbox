package main

import (
	"net/http"

	"github.com/codercollo/snippetbox/ui"
	"github.com/justinas/alice"
)

// The route() method returns a servemux containig our application routes
// Update the signature for the routes() method so that it returns a
// http.Handler instead of *http.ServeMux
// func (app *application) routes() *http.ServeMux {
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	//Use the http.FileServerFS() function to create a HTTP handler which
	//serves the embedded files in ui.Files. It's important to note that our
	//static files are contained in the "static" folder of the ui.Files
	//embedded filesystem. So, for example, our CSS stylesheet is located at
	//"static/css/main.css".This means that we no longer need to strip the prefix
	//from the request URL -- any requests that start with /static/ can
	//just be passed directly to the file server and the corresponding static
	//file will be served (so long as it exists).

	//leave the static files route unchanged
	// fileServer := http.FileServer(http.Dir("./ui/static"))
	// mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.Handle("GET /static/", http.FileServerFS(ui.Files))

	//update these route to use the new dynamic middleware chain followed by
	//the appropriate handler function.Note that because the alice ThenFunc()
	//method returns a http.Handler (rather than a http.HandlerFunc) we also
	//need to switch to registering the route using the mux.Handle() method

	// mux.HandleFunc("GET /{$}", app.home)
	// mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)
	// mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	// mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)
	//Add the five new routes, all of which use our 'dynamic' middleware chain

	//Create a new middleware chain containing the middleware specific to our
	//dynamic application routes.For now, this chain will only contain the
	//LoadAndSave session middleware but we'll add more to it later

	//Unprotected application routes using the "dynamic" middleware chain
	//use the nosurf middleware on all our 'dynamic' routes
	//Add the authenticate() middleware to the chain

	//Add a new GET /ping route
	mux.HandleFunc("GET /ping", ping)

	dynamic := alice.New(app.sessionManager.LoadAndSave, noSurf, app.authenticated)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.home))
	mux.Handle("GET /about", dynamic.ThenFunc(app.about))
	mux.Handle("GET /snippet/view/{id}", dynamic.ThenFunc(app.snippetView))
	mux.Handle("GET /user/signup", dynamic.ThenFunc(app.userSignup))
	mux.Handle("POST /user/signup", dynamic.ThenFunc(app.userSignupPost))
	mux.Handle("GET /user/login", dynamic.ThenFunc(app.userLogin))
	mux.Handle("POST /user/login", dynamic.ThenFunc(app.userLoginPost))

	//Protected(authenticated-only) application routes, using a new "protected"
	//middleware chain which includes the requiredAuthentication middleware
	protected := dynamic.Append(app.requiredAuthentication)

	mux.Handle("GET /snippet/create", protected.ThenFunc(app.snippetCreate))
	mux.Handle("POST /snippet/create", protected.ThenFunc(app.snippetCreatePost))
	mux.Handle("POST /user/logout", protected.ThenFunc(app.userLogoutPost))
	mux.Handle("GET /account/view", protected.ThenFunc(app.accountView))
	mux.Handle("GET /account/password/update", protected.ThenFunc(app.accountPasswordUpdate))
	mux.Handle("POST /account/password/update", protected.ThenFunc(app.accountPasswordUpdatePost))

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
