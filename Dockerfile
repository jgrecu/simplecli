FROM scratch

# GoReleaser (dockers_v2) places each platform's binary under $TARGETPLATFORM.
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/simplecli /

ENTRYPOINT ["/simplecli"]
