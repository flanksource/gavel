FROM docker.io/flanksource/base-image-gavel-runner:0.10.1@sha256:103bb4fc45e6fd63ad81ef28d2b01d3bf140a640c87cf8527cdc556578bbc682

COPY --chmod=0755 gavel /usr/local/bin/gavel
