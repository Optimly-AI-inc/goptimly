# goptimly (Go)

Client for the public [Optimly Brand Index](https://optimly.ai).
Module `github.com/Optimly-AI-inc/goptimly`.

Status: **MVP**. The index reads are anonymous HTTP `GET`s; BrandComm is the one
write surface, and its token is the only credential.

Contract: [llms.txt](https://optimly.ai/llms.txt) (the canonical description
of the public surface) and [public-data](https://optimly.ai/docs/public-data).

## Install

```sh
go get github.com/Optimly-AI-inc/goptimly
```

## Functions

```go
ctx := context.Background()
client := &http.Client{}

goptimly.GetLLMSTxt(ctx, client)                         // the site contract
goptimly.Query(ctx, client, "stripe")                    // text search over published sections
goptimly.QueryByUUID(ctx, client, brandID)               // identity lookup by UUID
goptimly.QueryBySlug(ctx, client, "stripe")              // identity lookup by slug
goptimly.GetBrandJSON(ctx, client, "stripe")             // Brand Profile (or disambiguation) JSON
goptimly.GetBrandLLMSTxt(ctx, client, "stripe")          // per-brand markdown twin
goptimly.GetBrandCommLLMSTxt(ctx, client)                // BrandComm instructions
goptimly.CreateBrandComm(ctx, client, brandID, "Hi")     // start a conversation -> token
goptimly.GetBrandComm(ctx, client, token)                // read a thread
goptimly.PostBrandComm(ctx, client, token, "Reply", nil) // reply / close
```

## Parity

This repo is one of five clients:
[Python](https://github.com/Optimly-AI-inc/optimly-index-python) ·
[TypeScript](https://github.com/Optimly-AI-inc/optimly-index-typescript) ·
[Go](https://github.com/Optimly-AI-inc/goptimly) ·
[Rust](https://github.com/Optimly-AI-inc/optimly-index-rust) ·
[Java](https://github.com/Optimly-AI-inc/optimly-index-java).
**A change to one must be applied to all five** — same function set, arguments,
and request shape.

## Development

The host needs Docker and nothing else:

```sh
make check     # build the image and run vet + tests inside Docker
make test      # tests only
```
