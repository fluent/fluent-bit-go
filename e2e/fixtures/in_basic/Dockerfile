ARG FB_VERSION=latest

FROM golang:1.22 AS builder
RUN apt-get update && apt-get install -y --no-install-recommends gcc && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY . .
RUN cd e2e/fixtures/in_basic && \
    CGO_ENABLED=1 GOOS=linux go build -buildmode=c-shared -o /out/in_basic.so .

FROM fluent/fluent-bit:${FB_VERSION}
COPY --from=builder /out/in_basic.so /fluent-bit/bin/in_basic.so
COPY e2e/fixtures/in_basic/fluent-bit.conf /fluent-bit/etc/fluent-bit.conf
CMD ["/fluent-bit/bin/fluent-bit", "--plugin", "/fluent-bit/bin/in_basic.so", "-c", "/fluent-bit/etc/fluent-bit.conf"]
