package main

import (
	"fmt"
	"log/slog"
	"os"
	"iManCred/creds"
)

func main(){
	if err := creds.SetCredentials(); err != nil {
		slog.Error("setCredentials", "err", err)
		os.Exit(1)
	}
	fmt.Println("keyring values stored.")
}