FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
ARG GIT_SHA=unknown
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X example.com/go-template/internal/build.Version=${VERSION} -X example.com/go-template/internal/build.GitSHA=${GIT_SHA}" -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
