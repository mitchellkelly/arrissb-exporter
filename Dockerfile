FROM golang:1.25.5-alpine3.23

COPY . /go/src/app/
WORKDIR /go/src/app/

RUN go get -d -v ./... && \
	# install the application
	go install -v ./...

FROM alpine:3.23

WORKDIR /opt/app
# copy the executable from build 0 to build 1 workdir
COPY --from=0 /go/bin/arrissb-exporter /bin/app

# run the application
CMD ["app"]
