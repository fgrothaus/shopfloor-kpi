FROM golang:1.27 AS build
WORKDIR /cmd
COPY . .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local go build -mod=vendor -o /collector ./cmd/collector

FROM alpine:3.20
COPY --from=build /collector /collector
ENTRYPOINT [ "/collector" ]