FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/hub .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hub /hub
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/hub"]
