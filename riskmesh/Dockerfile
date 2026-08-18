FROM golang:1.25-alpine AS build

ARG SERVICE
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/riskmesh-service ./cmd/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/riskmesh-service /riskmesh-service
EXPOSE 8080 9090
ENTRYPOINT ["/riskmesh-service"]
