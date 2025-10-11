// package ui

// import (
// 	"embed"
// )

// //instructs Go to store the files from our ui/static folder
// //in an embedded filesystem referenced by the global variable Files.

// //Update our application so that the template cache uses embedded HTML
// //template files, instead reading them from your hard disk at runtime.

// ////go:embed "static"
// // var Files embed.FS

// // //go:embed "html" "static"
// //
// //go:embed "html/*" "html/pages/*" "html/partials/*"
// var Files embed.FS

package ui

import "embed"

// Embed HTML templates and static files.
//go:embed "html" "static"
var Files embed.FS
