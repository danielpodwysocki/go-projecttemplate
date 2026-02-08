FROM golang:1.25-alpine as build

WORKDIR /app
RUN mkdir dist

COPY ./ /app/source

WORKDIR /app/source

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/dist/go-projecttemplate ./cmd/pet-api

RUN rm -rf /app/source


# squash all layers for a smaller image - don't preserve unnecessary data (eg. 
FROM scratch as prod

COPY --from=build / /

EXPOSE 3000
CMD /app/dist/go-projecttemplate
