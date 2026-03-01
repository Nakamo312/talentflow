package main

import "html/template"

var indexTmpl = template.Must(template.ParseFiles("templates/index.html"))
var successTmpl = template.Must(template.ParseFiles("templates/success.html"))
var loginTmpl = template.Must(template.ParseFiles("templates/login.html"))
var adminDashTmpl = template.Must(template.ParseFiles("templates/admin_dash.html"))
var adminDeniedTmpl = template.Must(template.ParseFiles("templates/admin_denied.html"))
