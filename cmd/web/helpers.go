package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-playground/form/v4"
	"github.com/justinas/nosurf"
)

//The serveError helper writes a log entry at Error level (including the request
//method and URL as attributes), then sends a generic 500 Internal Server Error
// response to the user

func (app *application) serveError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.logger.Error(err.Error(), "method", method, "url", uri)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// The clientError helper sends a specific stauts code and corresponding description
//to user. We'll use this later to send responses like400 "Bad Request" when there's a problem
//with the request that the user sent

func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

func (app *application) render(w http.ResponseWriter, r *http.Request, status int, page string, data templateData) {
	//Retrieve the appropriate template set from the cache based on the page
	//naem (like 'home.tmpl).If no entry exists in the cache with the
	//provided name, then create a new error and call the serverError() helper
	//methods that we made earlier and return
	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		app.serveError(w, r, err)
		return
	}

	//Initialize a new buffer
	buf := new(bytes.Buffer)

	//write the template to the buffer, instead of straight to the
	//http.ResponseWriter.If there's an error, call our serverError() helper
	//and then return
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.serveError(w, r, err)
		return
	}

	//Execute the template set and write the response body.Again, if ther
	//is any error we call the serverError() helper
	// err := ts.ExecuteTemplate(w, "base", data)
	// if err != nil {
	// 	app.serveError(w, r, err)
	// 	return
	// }

	//if the template is written to the buffer without any errors, we are safe
	//to go ahead and write the HTTP status code to http.RsponseWriter
	//write out the provided HTTP status code ('200 OK', '400 Bad Request' etc )
	w.WriteHeader(status)

	//Write the contents to the buffer to the http.ResponseWriter.Note this
	//is another time where we pass our http.ResponseWriter to a function that
	//takes an io.Writer
	buf.WriteTo(w)
}

// Create a newTemplateData() helper, which returns a templateData struct
// initialized with the current year.Note that we're not using the *http.Request
// parameter here at the moment, but we will do later
// Add the flash message to the template data, if one exists
// Add the authentication status to the template data
// Add the CSRF token
func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		CurrentYear:     time.Now().Year(),
		Flash:           app.sessionManager.PopString(r.Context(), "flash"),
		IsAuthenticated: app.isAuthenticated(r),
		CSRFToken:       nosurf.Token(r),
	}
}

//Create a new decodePostForm() helper method.The second parameter her, dst,
//is the target destination that we want to decode the form data into

func (app *application) decodePostForm(r *http.Request, dst any) error {
	//call ParseForm() on the request, in the same way that we did in our
	//snippetCreatePost handler

	err := r.ParseForm()
	if err != nil {
		return err
	}

	//call Decode() on our decoder instance, passing the target destination as
	//the first parameter
	err = app.formDecoder.Decode(dst, r.PostForm)
	if err != nil {
		//if we try to use an invalid target destination, the Decode() method
		//will return an error with the type *form.InvalidDecoderError. We use
		//errors.As() to check for this and raise a panic rather than returning
		//the error

		var InvalidDecoderError *form.InvalidDecoderError

		if errors.As(err, &InvalidDecoderError) {
			panic(err)
		}

		return err
	}

	return nil
}

// Return true if the current request is from an authenticated user, otherwise
// return false
func (app *application) isAuthenticated(r *http.Request) bool {
	//return app.sessionManager.Exists(r.Context(), "authenticatedUserID")
	//update our isAuthenticated() helper, so that instead of checking
	//the session data it now checks the request context to determine
	// if a user is authenticated or not.

	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}
	return isAuthenticated
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		trace  = string(debug.Stack())
	)
	app.logger.Error(err.Error(), "method", method, "uri", uri)
	if app.debug {
		body := fmt.Sprintf("%s\n%s", err, trace)
		http.Error(w, body, http.StatusInternalServerError)
		return
	}
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
