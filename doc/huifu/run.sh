#!/bin/bash
docker run --name huifu-sign --restart=always -d -v $PWD/certs:/usr/share/ca-certificate/certs -p 8080:8080 huifu-sign:v1.0