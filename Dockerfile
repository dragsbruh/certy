FROM golang:alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o app-bin .

FROM scratch

COPY --from=build /app/app-bin /app

ENTRYPOINT [ "/app" ]
