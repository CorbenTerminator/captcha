FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/captcha-demo ./cmd/demo

FROM scratch
COPY --from=build /out/captcha-demo /captcha-demo
USER 65532:65532
EXPOSE 3000
ENTRYPOINT ["/captcha-demo"]
CMD ["-addr", ":3000"]
