# golang:1.26-alpine == 1.26.5-alpine3.24, khớp `toolchain go1.26.5` trong go.mod
# và khớp alpine của tầng runtime bên dưới. Lệch hai con số đó ⇒ build trong
# Docker và build trên máy dev không còn là cùng một thứ.
FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.24
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
ENV TZ=Asia/Ho_Chi_Minh
WORKDIR /app
COPY --from=build /out/server /app/server
RUN mkdir -p /app/uploads && chown -R app:app /app
USER app
EXPOSE 8080
CMD ["/app/server"]
