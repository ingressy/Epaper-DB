FROM docker.io/library/golang:1.27-alpine as build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bridge-db .

FROM docker.io/library/alpine
RUN adduser -D -u 10001 db
USER db

COPY --from=build --chown=db:db /bridge-db /bridge-db
ENTRYPOINT [ "/bridge-db" ]
