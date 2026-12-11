# Two stages: the first one has the Go compiler, the second one has only the
# program. The final image is small and has nothing extra to attack.

FROM golang:1.27 AS build
WORKDIR /src

# The dependencies are copied first. Docker keeps this layer in its cache, so
# a code change does not download them again.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 gives one static file that needs no system libraries.
RUN CGO_ENABLED=0 go build -o /shortener ./cmd/shortener

# "static" has no shell and no package manager. "nonroot" runs the program as
# a normal user, not as root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /shortener /shortener
EXPOSE 8080
ENTRYPOINT ["/shortener"]
