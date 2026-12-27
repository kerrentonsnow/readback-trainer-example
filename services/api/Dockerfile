# Stage 1: a full Go toolchain that compiles the program
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api .

FROM build AS test
RUN go vet ./... && go test ./...

# Stage 2: only the finished binary, with no shell and no root user
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
ENTRYPOINT ["/api"]
