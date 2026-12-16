# syntax=docker/dockerfile:1

ARG SOURCE_IMAGE

FROM ${SOURCE_IMAGE}

ARG LIBEXPAT_VERSION

USER root
RUN apk --no-check-certificate add --no-cache --upgrade --force-overwrite "libexpat=${LIBEXPAT_VERSION}"
USER 1001
