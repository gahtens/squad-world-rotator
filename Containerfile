# SPDX-FileCopyrightText: 2026 gahtens <gahtens@rhoti.com>
#
# SPDX-License-Identifier: CC0-1.0

FROM golang:1.27-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/rotator ./cmd/rotator

FROM gcr.io/distroless/base-debian12

COPY --from=build /out/rotator /usr/local/bin/rotator

ENTRYPOINT ["/usr/local/bin/rotator"]
