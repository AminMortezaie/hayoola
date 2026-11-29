FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/hayoola ./cmd/hayoola
FROM alpine:3.22
RUN adduser -D -H hayoola
WORKDIR /app
COPY --from=build /out/hayoola /usr/local/bin/hayoola
COPY migrations/go ./migrations/go
USER hayoola
EXPOSE 8000
ENTRYPOINT ["hayoola"]
