FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local go build -o /kpi ./cmd/kpi

FROM alpine:3.20
COPY --from=build /kpi /kpi
ENTRYPOINT ["/kpi"]