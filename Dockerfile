FROM node:22-alpine AS web

WORKDIR /src/gwiki/web

RUN corepack enable && corepack prepare yarn@1.22.22 --activate

COPY web/package.json gwiki/web/yarn.lock ./
RUN yarn install --frozen-lockfile

COPY langs /src/gwiki/langs
COPY web ./
RUN yarn build

FROM golang:1.27.1-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /src/gwiki

COPY go.mod go.sum ./

RUN go mod download

COPY . .
COPY --from=web /src/gwiki/web/dist ./web/dist

RUN CGO_ENABLED=1 go build -o /out/gwiki ./cmd/gwiki

FROM alpine:3.24

RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 65532 gwiki \
    && mkdir -p /var/lib/data \
    && chown gwiki:gwiki /var/lib/data

WORKDIR /var/lib

COPY --from=builder /out/gwiki /usr/local/bin/gwiki

USER gwiki

EXPOSE 8000

VOLUME ["/var/lib/data"]

ENTRYPOINT ["gwiki"]
CMD ["-addr", ":8000"]
