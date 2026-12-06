# pdf

`pdf` generates PDFs from Typst templates through an HTTP service. Use it for reports, invoices, or other documents rendered by a Typst endpoint. For local, in-process rendering or editing existing PDFs, use a different tool.

## Install

```sh
go get github.com/rum-go-framework/pdf
```

PDF generation requires the external `typst` executable to be installed and on the `PATH` of the server process that handles compilation. Your Go application needs the full URL of that service's generation endpoint, including any route prefix.

## Usage

This program generates a receipt using an unauthenticated endpoint. Replace `http://localhost:8085/` with your generation endpoint. For a JWT-enabled endpoint, use `pdf.NewJwtAuth` with your token.

```go
package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"time"

	"github.com/rum-go-framework/pdf"
)

func main() {
	client, err := pdf.New("http://localhost:8085/")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const template = "= Receipt 1042\nPayment received: USD 49.00.\n"
	var output bytes.Buffer
	info, err := client.GeneratePDFFromString(ctx, &output, "", template, nil, nil)
	if err != nil {
		log.Fatalf("generate receipt (%s): %v\n%s", info.CorrelationID, err, info.Stderr)
	}

	if err := os.WriteFile("receipt.pdf", output.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
}
```

For a file-based example, see [the example module](./example).

## API

| Constructor or option | Behavior |
| --- | --- |
| `New(faasGateway string, opts ...Option) (*Client, error)` | Uses the supplied HTTP or HTTPS endpoint and omits the `Authorization` header. |
| `NewJwtAuth(authKey, faasGateway string, opts ...Option) (*Client, error)` | Requires a nonempty JWT and sets `Authorization` to the supplied string verbatim. |
| `WithTimeout(timeout time.Duration) Option` | Sets the HTTP client's timeout. The default is 120 seconds. Set it to zero to disable the HTTP client timeout. |
| `WithHTTPClient(client *http.Client) Option` | Replaces the default HTTP client with the supplied non-nil client and its settings. |
| `WithInsecureSkipVerify() Option` | Disables TLS certificate and hostname verification. Requires an `*http.Transport`, using the default transport as the starting point if the client's transport is nil. |

Each generation method returns `(ResponseInfo, error)`.

| Method parameters | Behavior |
| --- | --- |
| `Convert(ctx context.Context, w io.Writer, content string, templateData []byte, options []string, media []MediaFile)` | Compiles a template supplied as bytes and writes the decoded PDF to `w`. |
| `GeneratePDFFromFile(ctx context.Context, w io.Writer, content, templateFilePath string, options []string, media []MediaFile)` | Reads a local template file and writes the PDF to `w`. |
| `GeneratePDFFromString(ctx context.Context, w io.Writer, content, templateString string, options []string, media []MediaFile)` | Compiles Typst source supplied as a string and writes the PDF to `w`. |
| `SavePDF(ctx context.Context, content, templateFilePath, outputPath string, options []string, media []MediaFile)` | Reads a local template and creates or truncates the local output file. It closes the file and attempts to remove it if conversion or closing fails. |

- `content` is sent verbatim as a separate request field. Pass `""` for a self-contained template.
- A nil or empty `options` slice sends `--ignore-system-fonts`, `--font-path=fonts`, and `--diagnostic-format=short`. A nonempty slice replaces these defaults.
- Supply assets as `MediaFile{Name: name, Data: data}`, using the path expected by the template or compiler for `Name`. For example, a font under the default font path can use `fonts/Lato-Regular.ttf`. Later entries with the same name replace earlier ones.
- `ResponseInfo` contains `CorrelationID`, `Stdout`, and `Stderr`. Use `WithCorrelationID(ctx, id)` to set the request ID and `CorrelationIDFromContext(ctx)` to read it. The client generates a UUID if none is set. The response's `X-Correlation-ID`, then `X-Request-ID`, takes precedence when present. Check the returned metadata on errors too.

Reuse a configured client across goroutines. Keep shared inputs read-only, use separate or synchronized writers, and call `SavePDF` with distinct output paths for concurrent requests. The client has no `Close` method and closes HTTP response bodies itself. You close any writer you provide. Context cancellation applies to the HTTP exchange. The client buffers and decodes the response before writing the PDF.

## Errors

- Use `errors.Is` with `pdf.ErrInvalidGateway` for an empty endpoint and `pdf.ErrInvalidAuth` for an empty JWT. Supply a full endpoint URL with an `http` or `https` scheme and a host; otherwise construction returns a `*pdf.ConnectionError` for URLs that parse but fail that check (unparsable URLs return a `*url.Error`). Some other invalid URLs only fail on the first request.
- Use `errors.As` for `*pdf.HTTPError` on any status other than `200 OK`. It carries `StatusCode`, `Status`, `Body` and `CorrelationID` and matches `pdf.ErrConnection`.
- Use `errors.Is(err, pdf.ErrNotGenerated)` when the service reports a generation failure or omits PDF data from a successful HTTP response. Use `errors.As` for `*pdf.NotGeneratedError` to inspect `Message` and `CorrelationID`.
- Use `errors.As` for `*pdf.ConnectionError`, which covers unsupported URL schemes, request failures, response reads and malformed JSON in a `200 OK` response. `errors.Is(err, pdf.ErrConnection)` always matches, and when it wraps a cause `errors.Is` can also match that cause, such as `context.DeadlineExceeded` or `context.Canceled`.
- Check errors from local file operations, base64 decoding and output writes too. Missing templates produce a descriptive error that wraps `os.ErrNotExist`.

## Anti-patterns

- **Assuming custom flags extend the defaults.** To add a flag while keeping the default font and diagnostic behavior, pass the three default flags along with the new flag.
- **Applying `WithTimeout` before `WithHTTPClient`.** Options run in order, so apply `WithHTTPClient` first. Later options can mutate the supplied client. Finish configuration before sharing it.
- **Saving directly over a PDF you need to keep.** Generate to a temporary file in the same directory and rename it into place after success. `SavePDF` truncates an existing destination before contacting the service.

## Testing

The [Typst fixtures](./test/typst) include templates and supporting assets. The fixture loaders are private test helpers. The service-backed tests skip unless both `PDF_GENERATOR_ENDPOINT` and `PDF_GENERATOR_AUTH_KEY` are set for a JWT-enabled service. For application tests without Typst, point the client at an `httptest.Server` that returns the service response shape, such as HTTP 200 with a JSON `pdf` field containing base64-encoded PDF bytes.
