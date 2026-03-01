FROM golang:1.22-alpine AS build

WORKDIR /app
COPY . .
RUN go mod tidy && go mod download
RUN CGO_ENABLED=0 go build -o /server .

FROM alpine:3.19
COPY --from=build /server /server
COPY templates/ /templates/
EXPOSE 8080
WORKDIR /
CMD ["/server"]
