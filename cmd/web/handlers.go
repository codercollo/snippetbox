package main

import (
	"errors"
	"fmt"
	"net/http"

	"strconv"

	//"strings"
	//"unicode/utf8"

	"github.com/codercollo/snippetbox/internal/models"
	"github.com/codercollo/snippetbox/internal/validator"
)

// func home(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Add("Server", "Go")
// 	//Use the template.ParseFiles() function to read the template file into a
// 	//template set.If there's an error, we log the detailed error message, use
// 	// the http.Error() function to send an internal server error response to the
// 	// user, and then return from the handler so no subsequent code is executed
// 	//initialize a slice containing the paths to the two files. It's important
// 	//to note that the file containig our base template must be the *first*
// 	//file in the slice

// 	files := []string{
// 		"./ui/html/base.tmpl",
// 		"./ui/html/partials/nav.tmpl",
// 		"./ui/html/pages/home.tmpl",
// 	}

// 	//Use the template.ParseFiles() function to read the files and store the
// 	//templates in a template set.Notice that we use ... to pass the contents
// 	//of the files slice as variadic arguments

// 	ts, err := template.ParseFiles(files...)
// 	if err != nil {
// 		log.Print(err.Error())
// 		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
// 		return
// 	}

// 	//Then we use the Execute() method on the template set to write the
// 	//template content as the response body. The last parameter to Execute()
// 	//represents any dynamic data that we want to pass in, which for now we'll
// 	//leave as nil
// 	//use the ExecuteTemplate() method to write the content of the "base"
// 	//template as the response body

// 	err = ts.ExecuteTemplate(w, "base", nil)
// 	if err != nil {
// 		log.Print(err.Error())
// 		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
// 	}
// 	//w.Write([]byte("Hello from snippetbox"))
// }

// change the signature of the home handler so it is defined as a method against
// *application
func (app *application) home(w http.ResponseWriter, r *http.Request) {
	//w.Header().Add("Server", "Go")
	//panic("Oops! somethign went wrong") //deliberate panic

	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serveError(w, r, err)
		return
	}

	// for _, snippet := range snippets {
	// 	fmt.Fprintf(w, "%+v\n", snippet)
	// }

	// files := []string{
	// 	"./ui/html/base.tmpl",
	// 	"./ui/html/partials/nav.tmpl",
	// 	"./ui/html/pages/home.tmpl",
	// }

	// ts, err := template.ParseFiles(files...)
	// if err != nil {

	//Because the home handler is now a method against the application
	//struct it can access its fields, including the structured logger, we'll
	//use this to create a log entry at Error level containing the error
	// message, also including the request method and URI as attributes to
	//assist with debbuging

	// app.logger.Error(err.Error(), "method", r.Method, "url", r.URL.RequestURI())
	// http.Error(w, "Internal Server Error", http.StatusInternalServerError)

	//use the serveError() helper
	// app.serveError(w, r, err)
	// return

	//Call the newTemplateData() helper to get a templateData struct containig
	//the 'default' data (which for now is just the current year), and add the
	//snippet slice to it
	data := app.newTemplateData(r)
	data.Snippets = snippets

	//Use the new render helper
	//Pass the data to the render() helper as normal
	// app.render(w, r, http.StatusOK, "home.tmpl", templateData{
	// 	Snippets: snippets,
	// })
	app.render(w, r, http.StatusOK, "home.tmpl", data)
	//}

	// err = ts.ExecuteTemplate(w, "base", nil)
	// if err != nil {
	//Add we also need to update the code to use the structured logger too
	// 	app.logger.Error(err.Error(), "method", r.Method, "url", r.URL.RequestURI())
	// 	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	// }

	//create an instance of a template struct holding the slice of
	//snippets
	// data := templateData{
	// 	Snippets: snippets,
	// }

	//pass in the templateData struct when executing the template
	// err = ts.ExecuteTemplate(w, "base", data)
	// if err != nil {
	// 	app.serveError(w, r, err)
	// }

}

// func snippetView(w http.ResponseWriter, r *http.Request) {
// 	id, err := strconv.Atoi(r.PathValue("id"))
// 	if err != nil || id < 1 {
// 		http.NotFound(w, r)
// 		return
// 	}
// 	fmt.Fprintf(w, "Display a specific snippet with ID %d...", id)
// }

//Change the signature of the snippetView handler so it is defined as a method
//against *application

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	//use the snippetModel's Get() method to retrive the data for a
	//specific record based on its ID. If no matching record is found,
	//return a 404 Not Found response

	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serveError(w, r, err)
		}
		return
	}

	//write the snippet data as a plain-text HTTP response body
	// fmt.Fprintf(w, "%+v", snippet)
	// fmt.Fprintf(w, "Display a specific snippet with ID %d...", id)

	//initialize a slice containig the paths to the view.tmpl file,
	//plus the base layput and navigation partial that we made earlier.
	// files := []string{
	// 	"./ui/html/base.tmpl",
	// 	"./ui/html/partials/nav.tmpl",
	// 	"./ui/html/pages/view.tmpl",
	// }

	//parse the templae files..
	// ts, err := template.ParseFiles(files...)
	// if err != nil {
	// 	app.serveError(w, r, err)
	// 	return
	// }
	//Create an instance of a templateData struct holding the snippet data

	// data := templateData{
	// 	Snippet: snippet,
	// }

	//Add then execute them. Notice how we are passing in the snippet
	//data (a models.Snippet struct) as the final parameter?
	//pass in the templateData struct when executing the template
	// err = ts.ExecuteTemplate(w, "base" /*snippet*/, data)
	// if err != nil {
	// 	app.serveError(w, r, err)
	// }

	// And do the same thing again here...
	//Use the PopString() method to retrieve the value for the "flash" key.
	//PopString() also deletes the key and value from the session data, so it
	//acts like a one-time fetch.If there is no matching key in the session
	//data this will return the empty string
	//flash := app.sessionManager.PopString(r.Context(), "flash")

	data := app.newTemplateData(r)
	data.Snippet = snippet

	// //Use the new render helper
	// app.render(w, r, http.StatusOK, "view.tmpl", templateData{
	// 	Snippet: snippet,
	// })

	//Pass the flash message to the template
	//data.Flash = flash
	app.render(w, r, http.StatusOK, "view.tmpl", data)
}

// func snippetCreate(w http.ResponseWriter, r *http.Request) {
// 	w.WriteHeader(http.StatusAccepted)
// 	w.Write([]byte("Display a form for creating a new snippet..."))
// }

// Change the signature of the snippetCreate handler so it is defined as a method
// against *application
func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	//w.Write([]byte("Display a form for creating a new snippet..."))
	// update this handler to render form page
	data := app.newTemplateData(r)

	//Initialize a new snippetCreateForm instance and pass it to the template
	//Notice how this is also a great opportunity to set any default or
	//"initial" values for the form... here we set the initial value for the
	//snippet expiry to 365 days
	data.Form = snippetCreateForm{
		Expires: 365,
	}

	app.render(w, r, http.StatusOK, "create.tmpl", data)
}

//	func snippetCreatePost(w http.ResponseWriter, r *http.Request) {
//		w.WriteHeader(http.StatusCreated)
//		w.Write([]byte("Save a new snippet..."))
//	}
//
// Change the signature of the snippetCreatePost handler so it is defined as a method
// against *application

// Define a snippetCreateForm struct to represent the form data and validation
// errors for the form fields.Note that all the struct fields are deliberately
// exported(i.e start eith a capital letter).This is because struct fields
// must be exported in order to be read by the html/template package when
// rendering the template

//remove the explicit FieldErrors struct field and instead embed the Validator
//struct. Embedding this means that our snippetCreateForm 'inherits al the
//fields and methods of our Validator struct (including the FieldErrors field)
// type snippetCreateForm struct {
// 	Title       string
// 	Content     string
// 	Expires     int
// 	FieldErrors map[string]string
// }
//Update our snippetCreateForm struct to include struct tags which tell the
//decoder how to map HTML form values into the different struct fields.So, for
//example, here we're telling the decoder to store the value from the HTML form
//input with the name "title" in the Title field.The struct tag `form:"_"`
//tells the decoder to completely ignore a field during decoding

//type snippetCreateForm struct {
// 	Title   string
// 	Content string
// 	Expires int
// 	validator.Validator
// }

type snippetCreateForm struct {
	Title               string `form:"title"`
	Content             string `form:"content"`
	Expires             int    `form:"expires"`
	validator.Validator `form:"-"`
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {

	//creae some varibles holding dummy data.We'll remove these later on
	//during the build.
	// title := "0 snail"
	// content := "0 snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n- kobayanshi Issa"
	// expires := 7

	//First we call r.ParseForm() which adds any data in POST request bodies
	//to the r.PostForm map.This also works in the same way for PUT and PATCH
	//requests. If there are any errors , we use our app.ClientError() helper to
	//send a 440 Bad Request to the user.
	// err := r.ParseForm()
	// if err != nil {
	// 	app.clientError(w, http.StatusBadRequest)
	// 	return
	// }

	//Declare a new empty instance of the snippetCreateForm struct
	var form snippetCreateForm

	//Use the r.PostForm.Get() method to retrieve the title and the content
	//from the r.PostForm map

	// title := r.PostForm.Get("title")
	// content := r.PostForm.Get("content")

	//The r.PostForm.Get() method always returns the form data as a *string*
	//However, we're expecting our expires values to be a number, and want to
	//represent it in our Go code as an integer. so we need to manually convert
	//the form data to an integer using strconv.Atoi() and we send a 400 Bad Request respose if the conversion fails

	//expires, err := strconv.Atoi(r.PostForm.Get("expires"))
	// if err != nil {
	// 	app.clientError(w, http.StatusBadRequest)
	// 	return
	// }

	//Call the Decode() method of the form decoder, passing in the current
	//request and *a pointer* to our snippetCreateForm struct.This will
	//essentially fill our struct with the relevant values from the HTML form
	//if ther is a problem, we return a 400 Bad Request response to the client
	// err = app.formDecoder.Decode(&form, r.PostForm)
	// if err != nil {
	// 	app.clientError(w, http.StatusBadRequest)
	// 	return
	// }

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	//then validate and use the data as normal...

	//Create an instance of the snippetCreateForm struct containign the values
	//from the form and an empty map for any validation errors

	// form := snippetCreateForm{
	// 	Title:   r.PostForm.Get("title"),
	// 	Content: r.PostForm.Get("content"),
	// 	Expires: expires,
	// 	//FieldErrors: map[string]string{},
	// }

	//Initialize a map to hold any validation errors for the form fields
	// fieldErrors := make(map[string]string)

	//check that the title value is not blank and is not more than 100
	//characters long. If it fails either of those checks, add a message to the
	//errors map using the field name as the key
	//Update the validation checks so that they operate on the snippetCreateForm
	//instance

	// if strings.TrimSpace(title) == "" {
	// 	fieldErrors["title"] = "This field cannot be blank"
	// } else if utf8.RuneCountInString(title) > 100 {
	// 	fieldErrors["title"] = "This field cannot be more than 100 characters long"
	// }

	// //check that the Content value isn't blank
	// if strings.TrimSpace(content) == "" {
	// 	fieldErrors["content"] = "This field cannot be blank"
	// }

	// //check  the expires value matches one of the permitted values(1, 7, or 365)
	// if expires != 1 && expires != 7 && expires != 365 {
	// 	fieldErrors["expires"] = "This field must equal 1, 7, or 365 (days)"
	// }

	//Because the Validator struct is embedded by the snippetCreateForm struct,
	//we can call CheckField() directly on it to execute our validation checks.
	//CheckField() will add the provided key and error message to the
	//FieldErrors map if the check does not evaluate to true.For example, in
	//the first line here we "check that the form.Title is not blank ".In
	//the second, we "check  that the form.Title field has a maximum character
	//length of 100" and so on

	// if strings.TrimSpace(form.Title) == "" {
	// 	form.FieldErrors["title"] = "This field cannot be blank"
	// } else if utf8.RuneCountInString(form.Title) > 100 {
	// 	form.FieldErrors["title"] = "This field cannot be more than 100 characters long"
	// }

	//check that the Content value isn't blank
	// if strings.TrimSpace(form.Content) == "" {
	// 	form.FieldErrors["content"] = "This field cannot be blank"
	// }

	//check  the expires value matches one of the permitted values(1, 7, or 365)
	// if expires != 1 && expires != 7 && expires != 365 {
	// 	form.FieldErrors["expires"] = "This field must equal 1, 7, or 365 (days)"
	// }

	form.CheckField(validator.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters long")
	form.CheckField(validator.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validator.PermittedValue(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")

	//if there are any errors, dump them in a plain text HTTP respose and
	//return from the handler
	//if there are any validation errors, then re-display the create.tmpl template,
	//passing in the snippetCreateForm instance as dynamic data in the Form
	//field.Note that we use the HTTP status code 422 Unprocessable Entity
	//when sending the response to indicate that ther was a validation error

	// if len(fieldErrors) > 0 {
	// 	fmt.Fprint(w, fieldErrors)
	// 	return
	// }

	//Use the Valid() method to see if any of the checks failed.If they did,
	//then re-render the template passing in the form in the same wat as
	//before

	// if len(form.FieldErrors) > 0 {
	// 	data := app.newTemplateData(r)
	// 	data.Form = form
	// 	app.render(w, r, http.StatusUnprocessableEntity, "create.tmpl", data)
	// 	return
	// }

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "create.tmpl", data)
		return
	}

	//Pass the data to the  SnippetModel.Insert() method, receiving the
	//ID of the new record back

	//We also need to update this line to pass the data from the
	//snippetCreateForm instance to our Insert() method

	// id, err := app.snippets.Insert(title, content, expires)
	// if err != nil {
	// 	app.serveError(w, r, err)
	// 	return
	// }

	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serveError(w, r, err)
		return
	}

	//Use the Put() method to add a string value("Snippet successfully
	// created!") and the corresponfing key("flash") to the session data
	app.sessionManager.Put(r.Context(), "flash", "Snippet successfully created!")

	//Redirect the user to the relevant page for the snippet
	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)

	// w.WriteHeader(http.StatusCreated)
	// w.Write([]byte("Save a new snippet..."))
}

// Create a new userSignupForm struct
type userSignupForm struct {
	Name                string `form:"name"`
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

func (app *application) userSignup(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userSignupForm{}
	app.render(w, r, http.StatusOK, "signup.tmpl", data)
}

func (app *application) userSignupPost(w http.ResponseWriter, r *http.Request) {

	//Declare a zero-valued instance of our userSignupForm struct
	var form userSignupForm

	//Parse the form data into the userSignupForm struct
	err := app.decodePostForm(r, &form)
	if err != nil {

		app.clientError(w, http.StatusBadRequest)
		return
	}

	//validate the form contents using our helper function
	form.CheckField(validator.NotBlank(form.Name), "name", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid email address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")
	form.CheckField(validator.MinChars(form.Password, 8), "password", "This field must be at least 8 characters long")

	//If there are any errors, redisplay the signup form along with a 422
	//status code
	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data)
		return
	}

	//Try to create a new user record in the database.If the email already
	//exists then add an error messge to the form and re-display

	err = app.users.Insert(form.Name, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrDuplicateEmail) {
			form.AddFieldError("email", "Email address is already in use")

			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "signup.tmpl", data)
		} else {
			app.serveError(w, r, err)
		}
		return
	}
	//Otherwise add a confirmation flash message to the session confirming that
	//their signup worked
	app.sessionManager.Put(r.Context(), "flash", "Your signup was successful.Please log in.")

	//Add redirect the user to the login page
	http.Redirect(w, r, "/user/login", http.StatusSeeOther)
}

// Create a new userLoginForm struct
type userLoginForm struct {
	Email               string `form:"email"`
	Password            string `form:"password"`
	validator.Validator `form:"-"`
}

// Update the handler so it displays the login page
func (app *application) userLogin(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = userLoginForm{}
	app.render(w, r, http.StatusOK, "login.tmpl", data)
}

func (app *application) userLoginPost(w http.ResponseWriter, r *http.Request) {
	//Decode the form data into the userLoginForm struct
	var form userLoginForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	//Do some validation checks on the form.We check that both email and
	//password are provided, and also check the format of the email address as
	//a UX-nicety(in case the user makes a typo)
	form.CheckField(validator.NotBlank(form.Email), "email", "This field cannot be blank")
	form.CheckField(validator.Matches(form.Email, validator.EmailRX), "email", "This field must be a valid address")
	form.CheckField(validator.NotBlank(form.Password), "password", "This field cannot be blank")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data)
		return
	}

	//check whether the credentials are valid.If they're not, add a generic
	//non field error message and re-display the login page
	id, err := app.users.Authenticate(form.Email, form.Password)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddNonFieldError("Email or password is incorrect")

			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "login.tmpl", data)
		} else {
			app.serveError(w, r, err)
		}
		return
	}

	//Use the RenewToken() method on the current session to change the session
	//ID. It's good practise to generate a new session ID when the
	//authentication state or privilege levels changes for the user(e.g login
	//and logout operations)
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serveError(w, r, err)
		return
	}
	//Add the ID of the current user to the session, so that they are now
	//'loggen in'
	app.sessionManager.Put(r.Context(), "authenticatedUserID", id)

	//Add a flash message to the session to confirm to the user that they've been
	//logged in
	app.sessionManager.Put(r.Context(), "flash", "You've been logged in successfully!")

	//Use the PopString method to retrieve and remove a value from the session
	//data in the one step.If no matching key exists this will return the empty string
	path := app.sessionManager.PopString(r.Context(), "redirectPathAfterLogin")
	if path != "" {
		http.Redirect(w, r, path, http.StatusSeeOther)
	}

	//Redirect the user to the create snippet
	http.Redirect(w, r, "/snippet/create", http.StatusSeeOther)
}

func (app *application) userLogoutPost(w http.ResponseWriter, r *http.Request) {

	//Use the RenewToken() method on the current session to change the session
	//ID again
	err := app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serveError(w, r, err)
		return
	}

	//Remove the authenticatedUserID from the session data so that the user is 'logged out'
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")

	//Add a flash message to the session to confirm to the user that they've been
	//logged out
	app.sessionManager.Put(r.Context(), "flash", "You've been logged out successfully!")

	//redirect the user to application's home page
	http.Redirect(w, r, "/", http.StatusSeeOther)

}

func (app *application) about(w http.ResponseWriter, r *http.Request) {
	//w.Write([]byte("Hello welcome to about page!"))
	data := app.newTemplateData(r)
	app.render(w, r, http.StatusOK, "about.tmpl", data)
}

func (app *application) accountView(w http.ResponseWriter, r *http.Request) {
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	user, err := app.users.Get(userID)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	data := app.newTemplateData(r)
	data.User = user
	app.render(w, r, http.StatusOK, "account.tmpl", data)
}

type accountPasswordUpdateForm struct {
	CurrentPassword         string `form:"currentPassword"`
	NewPassword             string `form:"newPassword"`
	NewPasswordConfirmation string `form:"newPasswordConfirmation"`
	validator.Validator     `form:"-"`
}

func (app *application) accountPasswordUpdate(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Form = accountPasswordUpdateForm{}
	app.render(w, r, http.StatusOK, "password.tmpl", data)
}

func (app *application) accountPasswordUpdatePost(w http.ResponseWriter, r *http.Request) {
	var form accountPasswordUpdateForm
	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}
	form.CheckField(validator.NotBlank(form.CurrentPassword), "currentPassword", "This field cannot be blank")
	form.CheckField(validator.NotBlank(form.NewPassword), "newPassword", "This field cannot be blank")
	form.CheckField(validator.MinChars(form.NewPassword, 8), "newPassword", "This field must be at least 8 characters long")
	form.CheckField(validator.NotBlank(form.NewPasswordConfirmation), "newPasswordConfirmation", "This field cannot be blank")
	form.CheckField(form.NewPassword == form.NewPasswordConfirmation, "newPasswordConfirmation", "Passwords do not match")

	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form

		app.render(w, r, http.StatusOK, "password.tmpl", data)
		return
	}
	userID := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	err = app.users.PasswordUpdate(userID, form.CurrentPassword, form.NewPassword)
	if err != nil {
		if errors.Is(err, models.ErrInvalidCredentials) {
			form.AddFieldError("currentPassword", "Current password is incorrent")

			data := app.newTemplateData(r)
			data.Form = form
			app.render(w, r, http.StatusUnprocessableEntity, "password.tmpl", data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}
	app.sessionManager.Put(r.Context(), "flash", "Your password has been updated!")
	http.Redirect(w, r, "/account/view", http.StatusSeeOther)
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
