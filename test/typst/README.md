# Typst test templates

These fixtures exercise the Go PDF client's generation methods against a Typst service. The server must have `typst` installed and on its `PATH`. See the [module testing notes](../../README.md#testing) for the endpoint and JWT settings.

## Structure

| Directory | Coverage |
| --- | --- |
| `aero-navigator` | Aviation navigation log |
| `complete-document` | Multipage document |
| `dashing-dept-news` | Newsletter with an image |
| `elspub` | Academic publication with JSON, Markdown, an image, and fonts |
| `high-resolution` | Compilation with `--ppi 300` |
| `invalid-test` | Invalid Typst syntax |
| `options-test` | Compiler options |
| `plots-document` | Plots using the `plotst` package |
| `response-info-test` | Response metadata |
| `simple-test` | Basic template |

## Using fixtures in tests

The private `loadTemplate` helper in [the module tests](../../typst-pdf-generator_test.go) checks for a template at a path relative to `test/typst` and returns its path. The private `loadMediaFiles` helper takes a map from the names the template expects to local file paths, which the tests resolve from the module root. For example, the newsletter fixture maps `prometheus.png` to `test/typst/dashing-dept-news/prometheus.png`. The helper logs and skips unreadable assets.

## Adding templates

Create a directory for the fixture and keep its `.typ` file and required assets together. Add a constant for the template's relative path in `typst-pdf-generator_test.go`, then pass the template and its assets to the test's generation method.
