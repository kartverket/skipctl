FROM alpine
RUN apk add libcap

ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/skipctl /skipctl
RUN setcap cap_net_raw+ep /skipctl

USER 150:150
ENTRYPOINT ["/skipctl"]
