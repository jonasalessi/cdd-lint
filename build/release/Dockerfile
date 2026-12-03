# The toolchain that builds the static Linux release binaries: Go on Alpine,
# so cgo links the binary against musl. The digest fixes the image, so a moved
# tag cannot change what builds the release; Dependabot updates the tag and
# the digest together. The packages come from the Alpine 3.24 repository.
FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280

RUN apk add --no-cache build-base git \
 && git config --global --add safe.directory /src
