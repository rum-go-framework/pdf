package main

import (
	"context"
	"log"
	"time"

	"github.com/rum-go-framework/pdf"
)

func main() {
	client, err := pdf.New(
		"http://localhost:8085/",
		pdf.WithTimeout(120*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := pdf.WithCorrelationID(context.Background(), "my-correlation-id")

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
