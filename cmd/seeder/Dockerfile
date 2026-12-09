FROM golang:alpine AS build

WORKDIR /app

COPY . .

RUN command

RUN go mod download
RUN go build -o /app/build/main /app/cmd/seeder/main.go

FROM golang:alpine AS run

WORKDIR /app

COPY --from=build /app/build/main /app/build/main

ENTRYPOINT ["/app/build/main"]
