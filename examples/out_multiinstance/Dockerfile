ARG PLUGIN=out_multiinstance
ARG FLB_VERSION=latest

FROM golang:1.26.6 AS build-stage
ARG PLUGIN
WORKDIR /plugin
COPY . .
RUN make -C examples/${PLUGIN} tidy
RUN make -C examples/${PLUGIN} build

FROM fluent/fluent-bit:${FLB_VERSION} AS run-stage
ARG PLUGIN
COPY --from=build-stage /plugin/examples/${PLUGIN}/${PLUGIN}.so /fluent-bit/bin/plugin.so
COPY --from=build-stage /plugin/examples/${PLUGIN}/fluent-bit.yaml /fluent-bit/etc/fluent-bit.yaml
CMD ["/fluent-bit/bin/fluent-bit", "-e", "/fluent-bit/bin/plugin.so", "-c", "/fluent-bit/etc/fluent-bit.yaml"]
