# The toolchain that builds the static Linux release binaries: Go on Alpine,
# so cgo links the binary against musl. The digest fixes the image, so a moved
# tag cannot change what builds the release; Dependabot updates the tag and
# the digest together. The packages come from the Alpine 3.24 repository.
FROM golang:1.27.0-alpine3.24@sha256:4c9fe60190a2a3350ddc51de80d0224b8a6698d12bdfc999fee45ea9d6c46dbc

RUN apk add --no-cache build-base git \
 && git config --global --add safe.directory /src
