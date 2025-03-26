#!/bin/bash
# 数据表->数据结构
# tips: ./xorm reverse mysql $username:$password@tcp\($host\)/$dbname?charset=utf8 配置文件目录 输出目录
#cd $GOPATH/pkg/mod/github.com/go-xorm/xorm@v0.7.9
#go install  github.com/go-xorm/cmd/xorm
./xorm reverse mysql nft:XKpRZfRiMGFtajHw@tcp\(82.157.239.63:3306\)/nft?charset=utf8 models/modelTpl models/