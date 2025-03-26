FROM alpine:latest
RUN apk add -U tzdata
VOLUME ["/data/logs/cm-app-api/","/data/cm-service/tmp/"]
COPY ["./app/cm-app-api","/data/cm-service/cm-app-api"]
COPY ["./app/config","/data/cm-service/config"]
WORKDIR /data/cm-service
EXPOSE 40001
ENTRYPOINT ["/data/cm-service/cm-app-api", "-c", "/data/cm-service/app_dev.yaml"]
