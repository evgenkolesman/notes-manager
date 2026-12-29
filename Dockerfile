FROM golang:1.27 AS build
WORKDIR /src

# dependencies first: this layer is rebuilt only when they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /notes-manager .

# the result is one binary: no shell, no Go, not root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /notes-manager /notes-manager

# inside a container "localhost" would be reachable only from the container itself
ENV HTTP_HOST=0.0.0.0
EXPOSE 8090
ENTRYPOINT ["/notes-manager"]
