/*
Learn Go Programming by Building Projects with freeCodeCamp.org
Project #3: Bookstore Management System (with MySql DB)

Within go-bookstore directory, run the following commands:

$ go mod init github.com/DianaCohenCS/go-bookstore
// this initializes the module to manage all its dependencies

// ready to import packages and use them in our project...
$ go get "github.com/jinzhu/gorm"
// ORM library for Go, to interact with our MySQL database
$ go get "github.com/jinzhu/gorm/dialects/mysql"
// MySQL dialect for GORM, to enable MySQL support in our project

$ go get "github.com/gorilla/mux"
// download this package to be used in our project
// its dependency will be registered in our "go.mod" file

To test our API one can use POSTMAN, we use Thunder Client extension for VSCode instead
*/

package main

import (
	"log"
	"net/http"

	"github.com/DianaCohenCS/go-bookstore/pkg/routes"
	"github.com/gorilla/mux"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	http.Handle("/", r)
	log.Fatal(http.ListenAndServe(":9010", r))
}
