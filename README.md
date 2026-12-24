# HTTP Client

A collection of Go examples covering HTTP requests, JSON handling, DNS, and URI parsing. Each chapter is organized into focused, self-contained exercises with accompanying tests where applicable.

## Overview

This repository is a hands-on learning project for working with web protocols in Go. It demonstrates the standard library APIs used to make HTTP requests, encode and decode JSON, resolve domains, and inspect URL components.

## Project Structure

```text
.
├── ch_1_http/
│   ├── 01_http/              # Basic HTTP GET request and response body handling
│   ├── 02_http_url/          # Requesting a URL and formatting JSON output
│   └── 03_net_http/          # HTTP helpers and pretty-printing JSON
├── ch_2_json/
│   ├── 01_json_syntax/       # JSON syntax examples
│   ├── 02_decoding_json/     # Streaming JSON decoding with json.Decoder
│   ├── 03_unmarshal_json/    # Unmarshaling JSON into Go structs
│   ├── 04_marshal_json/      # Marshaling Go values into JSON
│   └── 05_map_string_interface/ # Decoding dynamic JSON into maps
├── ch_3_dns/
│   ├── 01_web_addresses/     # DNS-over-HTTPS lookup using Cloudflare's resolver
│   ├── 02_dns/               # Extracting a hostname from a URL
│   └── 03_sub_domains/       # Fetching API data from a subdomain
├── ch_4_uri/
│   ├── 01_sections_of_url/   # Parsing URL components with net/url
│   └── 02_protocols/         # Building a mailto URI
├── go.mod
└── README.md
```

## Requirements

- Go 1.25.4 or later

## Getting Started

Clone the repository and move into the project directory:

```sh
git clone https://github.com/cHANGTEEZY/http-client.git
cd http-client
```

Run an example that includes a `main` function:

```sh
go run ./ch_1_http/01_http
```

Run the tests for a specific package:

```sh
go test ./ch_2_json/02_decoding_json
```

Run all tests:

```sh
go test ./...
```

> Some examples make live requests to `api.boot.dev` or `1.1.1.1`, so an internet connection is required when running them.

## Topics Covered

- Making HTTP requests with `net/http`
- Reading and closing response bodies
- Decoding and encoding JSON with `encoding/json`
- Working with dynamic JSON using `map[string]any`
- Querying DNS records over HTTPS
- Extracting hosts and subdomains from URLs
- Parsing URI components with `net/url`

## Notes

- Each directory is a separate Go package.
- Packages containing tests can be validated independently with `go test ./<path>`.
- The repository is intended for learning and reference purposes.
