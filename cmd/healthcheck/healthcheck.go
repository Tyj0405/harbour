package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"connectrpc.com/grpchealth"
)

func main() {
	var url, service string

	switch len(os.Args) {
	case 2:
		url = os.Args[1]
		service = ""
	case 3:
		url = os.Args[1]
		service = os.Args[2]
	default:
		log.Printf("Usage: %s <url> [service]\n", os.Args[0])
		os.Exit(1)
	}

	client := grpchealth.NewClient(http.DefaultClient, url)
	res, err := client.Check(context.Background(), &grpchealth.CheckRequest{Service: service})
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	log.Println(res)
}
