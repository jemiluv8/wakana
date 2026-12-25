package main

import (
	"time"

	"github.com/muety/wakapi/cmd"
)

func main() {
	time.Local = time.UTC
	cmd.Execute()
}
