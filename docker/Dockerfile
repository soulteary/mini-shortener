FROM golang:1.27.5-alpine3.24 AS Builder
WORKDIR /app
ADD * .
RUN go build -ldflags "-w -s" -v .

FROM alpine:3.24
WORKDIR /app
COPY --from=Builder /app/mini-shortener ./
COPY --from=Builder /app/rules          ./
CMD [ "./mini-shortener" ]