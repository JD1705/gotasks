package main

import (
	"log"
	"os"
)

var file, _ = os.OpenFile("logs/app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
var logger = log.New(
	file,
	"[APP] ",
	log.Ldate|log.Ltime|log.Lshortfile,
)
