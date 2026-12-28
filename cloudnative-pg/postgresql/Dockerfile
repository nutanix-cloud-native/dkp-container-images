# syntax=docker/dockerfile:1
ARG SOURCE_IMAGE
ARG CLEAN_CA_IMAGE=cgr.dev/chainguard/static:latest@sha256:9616212efb30553fb3426d2ce6dc82ff0c0199b209052683a76401331b654b80

FROM ${CLEAN_CA_IMAGE} AS certs

FROM ${SOURCE_IMAGE}

ARG PG_MAJOR_VERSION

USER root

RUN apt-get update && \
	apt-get install -y --no-install-recommends postgresql-${PG_MAJOR_VERSION}-pgvector && \
	apt-get clean && \
	rm -rf /var/lib/apt/lists/* && \
	sed -i -E '/emSign_ECC_Root_CA_-_G3|AAA_Certificate_Services/d' /etc/ca-certificates.conf && \
	find /usr/share/ca-certificates /etc/ssl/certs \( -iname '*emSign*' -o -iname '*AAA_Certificate_Services*' \) -delete

# Debian bookworm ca-certificates still ships the compromised eMudhra roots.
# Replace the bundle after apt so a package trigger cannot restore it.
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

USER postgres
