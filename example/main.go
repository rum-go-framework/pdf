package main

import (
	"context"
	"log"
	"time"

	typstpdfgenerator "github.com/4sigma/typstpdfgenerator"
)

func main() {
	client, err := typstpdfgenerator.New(
		"http://localhost:8085/",
		typstpdfgenerator.WithTimeout(120*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := typstpdfgenerator.WithCorrelationID(context.Background(), "my-correlation-id")

	info, err := client.SavePDF(
		ctx,
		"",             // content
		"template.typ", // template file
		"output.pdf",   // output file
		nil,            // options
		nil,            // media
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("generated PDF, correlation_id=%s", info.CorrelationID)
}
