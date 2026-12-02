# The toolchain that builds the static Linux release binaries: Go on Alpine,
# so cgo links the binary against musl. The digest fixes the image, so a moved
# tag cannot change what builds the release; Dependabot updates the tag and
# the digest together. The packages come from the Alpine 3.24 repository.
FROM golang:1.26.11-alpine3.24@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab

RUN apk add --no-cache build-base git \
 && git config --global --add safe.directory /src
