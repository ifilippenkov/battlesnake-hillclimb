FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
ARG VERSION=container
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /snake ./cmd/snake

FROM scratch
COPY --from=build /snake /snake
COPY configs/champion.json /configs/champion.json
ENV PORT=8080 WEIGHTS_FILE=/configs/champion.json MOVE_BUDGET_MS=45
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/snake"]
