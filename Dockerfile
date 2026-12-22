FROM golang:1.26.12 AS build

ENV PATH="/usr/local/go/bin:${PATH}" \
    CGO_ENABLED=0 \
    GO111MODULE=on

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags "-s -w" -o /out/shopyou .

FROM build AS development

CMD ["go", "run", "."]

FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/shopyou /app/shopyou
COPY public /app/public
COPY resources /app/resources

ENTRYPOINT ["/app/shopyou"]
