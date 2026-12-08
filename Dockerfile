FROM node:22-alpine AS web
WORKDIR /w
COPY web/package.json web/tsconfig.json ./
RUN npm install
COPY web/src src
RUN npx tsc --outDir /out

FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY *.go ./
COPY static static
COPY --from=web /out/app.js static/app.js
RUN go mod tidy && CGO_ENABLED=0 go build -ldflags="-s -w" -o /webmail .

FROM alpine:3
RUN adduser -D -u 10001 app && mkdir /data && chown app /data
COPY --from=build /webmail /usr/local/bin/webmail
USER app
ENV DATA_FILE=/data/db.json BIND=:8080
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/health || exit 1
CMD ["webmail"]
