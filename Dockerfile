FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/wallet ./cmd/wallet

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/wallet ./wallet
EXPOSE 8080
ENTRYPOINT ["./wallet"]
