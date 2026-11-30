ARG FB_VERSION=latest

FROM golang:1.22 AS builder
RUN apt-get update && apt-get install -y --no-install-recommends gcc && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY . .
RUN cd e2e/fixtures/out_multiinstance && \
    CGO_ENABLED=1 GOOS=linux go build -buildmode=c-shared -o /out/out_multiinstance.so .

FROM fluent/fluent-bit:${FB_VERSION}
COPY --from=builder /out/out_multiinstance.so /fluent-bit/bin/out_multiinstance.so
COPY e2e/fixtures/out_multiinstance/fluent-bit.conf /fluent-bit/etc/fluent-bit.conf
CMD ["/fluent-bit/bin/fluent-bit", "--plugin", "/fluent-bit/bin/out_multiinstance.so", "-c", "/fluent-bit/etc/fluent-bit.conf"]
