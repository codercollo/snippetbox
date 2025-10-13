package main

import (
	"crypto/tls"
	"database/sql"
	"flag"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/codercollo/snippetbox/internal/models"
	//Import the models package that we just created.You need to prefix this with
	//whatever model path you set up back in chapter 02.01(Project setup and creating
	//a module) so that the import statement looks like this:
	//"{your-module-path}/internal/models".If you can't remember what module path you
	//used, you can find it at the top of the go.mod file

	"github.com/alexedwards/scs/mysqlstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"

	// new import
	_ "github.com/go-sql-driver/mysql"
)

//Define an application struct to hold the application-wide dependencies for the
//web application.For now we'll only include the structured logger, but we'll
//add more to this as the build progresses

// Add a snippets field to the application struct. This will aloow us to
// make the SnippetModel object available to our handlers
// Add a templateCache field to the application struct.
// Add a formDecoder field to hold a pointer to a form.Decoder instance
// Add a new sessionManager field to the application struct
// Add a new users field to the application struct
// update to new interface types ; UserModelInterface  and  SnippetModelInterface
// Add a new debug field
type application struct {
	logger *slog.Logger
	//snippets       *models.SnippetModel
	snippets       models.SnippetModelInterface
	templateCache  map[string]*template.Template
	formDecoder    *form.Decoder
	sessionManager *scs.SessionManager
	//users          *models.UserModel
	users models.UserModelInterface
	debug bool
}

func main() {
	//define a new command-line flag with the name 'addr', a default value of ":4000"
	//and some short help text explain what the flag controls. the value of the
	//flag will be stored in the addr variable at runtime
	addr := flag.String("addr", ":4000", "HTTP network address")

	//Importantly, we use the flag.Parse() function to parse the command-line flag.
	//this reads in the command-line flag value and assigns it to the addr
	//variable. You need to call this *before* you use the addr variable
	//otherwise it will always contain the default value of ":4000".If any errors are
	//encountered during parsing the application will be terminated.
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	//define a new command line flag for the MySQL DSN string
	dsn := flag.String("dsn", "web:c@ndyBAR111@tcp(localhost:3306)/snippetbox?parseTime=true", "MySQL data source name")

	//Create a new debug flag with the default value of false
	debug := flag.Bool("debug", false, "Enable debug mode")

	//pool into the separete openDB() function below we pass openDB() the DSN
	//from the command-line flag
	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	// We also defer a call to db.Close(), so that the connection pool is closed
	//before the main() function exits.
	defer db.Close()

	//Initialize a new instance of our application struct, containing the
	//depndencies(for now, just the structured logger)

	//Initialize a models.SnippetModel instance containing the connection pool
	//and add it to the application dependencies.

	//Initialize a new template cache...
	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	//initialize a decoder instance...
	formDecoder := form.NewDecoder()

	//use the scs.New() function to initialize a new session manager.Then
	//we configure it to use our MySQL database as the session store, and set a
	//lifetime of 12 hours (so that sessions automatically expire 12 hours
	// after first being created).
	sessionManager := scs.New()
	sessionManager.Store = mysqlstore.New(db)
	sessionManager.Lifetime = 12 * time.Hour

	//Make sure that the Secure attribute is set on our session cookies
	//setting this means that the cookie will only be sent by a user's web
	//browser when a HTTPS connection is being used(and won't be sent over an
	//unsecure HTTP connection)
	sessionManager.Cookie.Secure = true

	//And add it to the application dependencies
	//Add the session manager to our application dependencies
	//Initialize a models.UserModel instance and add it to the application dependecies
	//Add the debug flag value to the application struct
	app := &application{
		logger:         logger,
		snippets:       &models.SnippetModel{DB: db},
		templateCache:  templateCache,
		formDecoder:    formDecoder,
		sessionManager: sessionManager,
		users:          &models.UserModel{DB: db},
		debug:          *debug,
	}

	// mux := http.NewServeMux()
	//create a file server which serves files out of the "./ui/static "directory
	//Note that the path given to the htttp.Dir function is relative to the project
	//directory root
	// fileServer := http.FileServer(http.Dir("./ui/static/"))

	//Use the mux,Handle() function to register the file server as the handler for
	//all URL paths the start with "/static/". For matching paths, we strip the
	//"/static/" prefix before the request reaches the file server
	// mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	// mux.HandleFunc("GET /{$}", home)
	// mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	// mux.HandleFunc("GET /snippet/create", snippetCreate)
	// mux.HandleFunc("POST /snippet/create", snippetCreatePost)

	//Swap the route declarations to use the application struct's methods as the
	//handler functions

	// mux.HandleFunc("GET /{$}", app.home)
	// mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)
	// mux.HandleFunc("GET /snippet/create", app.snippetCreate)
	// mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	//The value returned from the flag.String() function is a pointer to the flag
	//value, not the value itself.So in this code, that means the addr variable
	//is actually a pointer, and we need to derefernce it(i.e prefix it with
	//the  * symbol) before using it.Note that we're using the log.Printf()
	//function to interpolate the adddress with the log message

	//log.Print("Starting server on :4000")
	// log.Printf("Staring server on %s", *addr)

	//And we pass the dereferenced addr pointer to http.ListenAndServe() too.
	//err := http.ListenAndServe(":4000", mux)
	// err := http.ListenAndServe(*addr, mux)
	// log.Fatal(err)

	//Initialize a tls.Config struct to hold the non-default TLS settings we
	//want the server to use.In this case the only thing that we're changing
	//is the curve preferences value, so that only elliptic curves with
	//assembly implementations are used.
	tlsConfig := &tls.Config{
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
	}

	//Initialize a new http.Server struct.We set the Addr and Handler fields so
	//that the server uses the same network address and route as before
	//set the server's TLSConfig field to use the tlsConfig variable we just created
	srv := &http.Server{
		Addr:    *addr,
		Handler: app.routes(),
		//create a *log.Logger from our structured logger handler, which writes
		//log entries at Error level, and assign it to the Errorlog field. If
		//you would prefer to log the server errors at Warn level instead, you
		//could pass slog.LevelWarn as the final parameter
		ErrorLog:  slog.NewLogLogger(logger.Handler(), slog.LevelError),
		TLSConfig: tlsConfig,
		//Add Idle, Read and Write timeouts to the server
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Info("Starting server", "addr", *addr)

	//call the new app.routes()methos to get the servemux containing our routes
	//and pass that to http.ListenAndServe()
	// err = http.ListenAndServe(*addr, app.routes())
	// logger.Error(err.Error())
	// os.Exit(1)

	//call the ListenAndServe() method on our new http.Server struct to start
	//the server
	// err = srv.ListenAndServe()
	// logger.Error(err.Error())
	// os.Exit(1)
	//use the listenAndServeTLS() method to start the HTTPS server.
	//we pass in the paths to the TLS certificate and corresponding private key as
	//the two parameters
	err = srv.ListenAndServeTLS("./tls/cert.pem", "./tls/key.pem")
	logger.Error(err.Error())
	os.Exit(1)

}

//The openDB() function wraps sql.Open() adn returns a sql.DB connection pool
// for a given DSN

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
