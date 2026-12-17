# The toolchain that builds the static Linux release binaries: Go on Alpine,
# so cgo links the binary against musl. The digest fixes the image, so a moved
# tag cannot change what builds the release; Dependabot updates the tag and
# the digest together. The packages come from the Alpine 3.24 repository.
FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868

RUN apk add --no-cache build-base git \
 && git config --global --add safe.directory /src
