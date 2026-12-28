# syntax=docker/dockerfile:1

# From image should be `gcr.io/k8s-staging-sig-storage/objectstorage-controller`.
ARG SOURCE_IMAGE
ARG CLEAN_CA_IMAGE=cgr.dev/chainguard/static:latest@sha256:9616212efb30553fb3426d2ce6dc82ff0c0199b209052683a76401331b654b80

FROM ${CLEAN_CA_IMAGE} AS certs

FROM ${SOURCE_IMAGE}

USER root

# The upstream image is distroless and has no shell. Its trust store is this
# one bundle, and Debian has not yet published a ca-certificates package that
# drops the compromised eMudhra roots.
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

USER 65532:65532

# Same ENTRYPOINT as in the SOURCE_IMAGE
ENTRYPOINT ["/controller"]
