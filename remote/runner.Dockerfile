FROM docker.io/flanksource/base-image-gavel-runner:0.11.1@sha256:32adf631ed686031ae1a7a638cfa68fbf96bec77fb22c7d4ae5cbde092781b1d

COPY --chmod=0755 gavel /usr/local/bin/gavel
