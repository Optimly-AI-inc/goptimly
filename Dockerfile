# syntax=docker/dockerfile:1
#
# Build and test image for the Go client. The host needs only Docker: this
# image supplies the toolchain, so a contributor without Go installed can run
# the whole pipeline with `make test`.
FROM golang:1.27-alpine

# -race needs cgo, and cgo needs a C toolchain that the alpine base does not
# carry. Keep cgo enabled and install the compiler; without this the race
# detector silently degrades to a plain run or fails outright.
RUN apk add --no-cache build-base

ENV GOFLAGS=-mod=readonly \
    GOTOOLCHAIN=local

WORKDIR /src

# Copy the module files first so the dependency layer is cached independently
# of source edits. There are no third-party requirements yet; `go mod download`
# still validates go.sum once dependencies exist.
COPY go.mod ./
RUN go mod download

COPY . .

# `go vet` catches the mistakes a compiler accepts; `go test -race` exercises
# the concurrent paths an HTTP client will eventually have.
RUN go vet ./... && go test -race -count=1 ./...
