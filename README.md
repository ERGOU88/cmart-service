# 说明文档

### 开发语言
```
Golang1.18.4
```
              
### 开发环境与版本
```
macOs Mojave 10.14.6
mysql5.7.34 主从架构
redis5.0 集群架构
pulsar2.7.1 消息中间件
Golang1.18.4 编程语言版本
```

### IDE与版本
```
IntelliJ IDEA  2020.1.2
```

### 第三方服务与SDK
```
腾讯云对象存储(COS)
腾讯云短信服务(SMS)
腾讯云一键登录
腾讯云内容安全检测(TMS)
腾讯云pulsar消息中间件
友盟推送
支付宝支付
微信支付
```

### 依赖库
```
github.com/antlinker/go-dirtyfilter v1.2.0
github.com/apache/pulsar-client-go v0.8.1
github.com/dgrijalva/jwt-go v3.2.0+incompatible
github.com/garyburd/redigo v1.6.3
github.com/gin-contrib/gzip v0.0.6
github.com/gin-gonic/gin v1.8.1
github.com/go-pay/gopay v1.5.81
github.com/go-sql-driver/mysql v1.6.0
github.com/go-xorm/core v0.6.3
github.com/go-xorm/xorm v0.7.9
github.com/json-iterator/go v1.1.12
github.com/lestrrat/go-file-rotatelogs v0.0.0-20180223000712-d3151e2a480f
github.com/mojocn/base64Captcha v1.3.5
github.com/nsqio/go-nsq v1.1.0
github.com/parnurzeal/gorequest v0.2.16
github.com/rs/xid v1.4.0
github.com/spf13/viper v1.12.0
github.com/streadway/amqp v1.0.0
github.com/tencentyun/cos-go-sdk-v5 v0.7.35
github.com/tencentyun/qcloud-cos-sts-sdk v0.0.0-20220628083612-c68ec095db2b
github.com/tencentyun/tls-sig-api-v2-golang v1.3.0
github.com/tencentyun/vod-go-sdk v1.0.4
github.com/zheng-ji/goSnowFlake v0.0.0-20180906112711-fc763800eec9
go.uber.org/zap v1.21.0
golang.org/x/crypto v0.0.0-20220622213112-05595931fe9d
golang.org/x/net v0.0.0-20220708220712-1185a9018129
gopkg.in/ldap.v2 v2.5.1
github.com/99designs/keyring v1.1.6 
github.com/AthenZ/athenz v1.10.39 
github.com/DataDog/zstd v1.5.0
github.com/antlinker/go-cmap v0.0.0-20160407022646-0c5e57012e96 
github.com/apache/pulsar-client-go/oauth2 v0.0.0-20220120090717-25e59572242e 
github.com/ardielle/ardielle-go v1.5.2 
github.com/beorn7/perks v1.0.1 
github.com/cespare/xxhash/v2 v2.1.1
github.com/clbanning/mxj v1.8.4
github.com/danieljoos/wincred v1.0.2
github.com/davecgh/go-spew v1.1.1 
github.com/dvsekhvalnov/jose2go v0.0.0-20200901110807-248326c1351b 
github.com/elazarl/goproxy v0.0.0-20220529153421-8ea89ba92021 	github.com/fastly/go-utils v0.0.0-20180712184237-d95a45783239 
github.com/fsnotify/fsnotify v1.5.4 
github.com/gin-contrib/pprof v1.4.0
github.com/gin-contrib/sse v0.1.0 
github.com/go-playground/locales v0.14.0 // indirect
github.com/go-playground/universal-translator v0.18.0 // indirect
github.com/go-playground/validator/v10 v10.10.0 // indirect
github.com/goccy/go-json v0.9.7 // indirect
github.com/godbus/dbus v0.0.0-20190726142602-4481cbc300e2 // indirect
github.com/gogo/protobuf v1.3.2 // indirect
github.com/golang-jwt/jwt v3.2.2+incompatible // indirect
github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0 // indirect
github.com/golang/protobuf v1.5.2 // indirect
github.com/golang/snappy v0.0.1 // indirect
github.com/google/go-querystring v1.0.0 // indirect
github.com/gsterjov/go-libsecret v0.0.0-20161001094733-a6f4afe4910c // indirect
github.com/hashicorp/hcl v1.0.0 // indirect
github.com/jehiah/go-strftime v0.0.0-20171201141054-1d33003b3869 // indirect
github.com/jonboulle/clockwork v0.3.0 // indirect
github.com/keybase/go-keychain v0.0.0-20190712205309-48d3d31d256d // indirect
github.com/klauspost/compress v1.10.8 // indirect
github.com/konsorten/go-windows-terminal-sequences v1.0.3 // indirect
github.com/leodido/go-urn v1.2.1 // indirect
github.com/lestrrat/go-envload v0.0.0-20180220120943-6ed08b54a570 // indirect
github.com/lestrrat/go-strftime v0.0.0-20180220042222-ba3bf9c1d042 // indirect
github.com/linkedin/goavro/v2 v2.9.8 // indirect
github.com/magiconair/properties v1.8.6 // indirect
github.com/mattn/go-isatty v0.0.14 // indirect
github.com/matttproud/golang_protobuf_extensions v1.0.1 // indirect
github.com/mitchellh/go-homedir v1.1.0 // indirect
github.com/mitchellh/mapstructure v1.5.0 // indirect
github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
github.com/modern-go/reflect2 v1.0.2 // indirect
github.com/mozillazg/go-httpheader v0.2.1 // indirect
github.com/mtibben/percent v0.2.1 // indirect
github.com/pelletier/go-toml v1.9.5 // indirect
github.com/pelletier/go-toml/v2 v2.0.1 // indirect
github.com/pierrec/lz4 v2.0.5+incompatible // indirect
github.com/pkg/errors v0.9.1 // indirect
github.com/pmezard/go-difflib v1.0.0 // indirect
github.com/prometheus/client_golang v1.11.1 // indirect
github.com/prometheus/client_model v0.2.0 // indirect
github.com/prometheus/common v0.26.0 // indirect
github.com/prometheus/procfs v0.6.0 // indirect
github.com/sirupsen/logrus v1.6.0 // indirect
github.com/spaolacci/murmur3 v1.1.0 // indirect
github.com/spf13/afero v1.8.2 // indirect
github.com/spf13/cast v1.5.0 // indirect
github.com/spf13/jwalterweatherman v1.1.0 // indirect
github.com/spf13/pflag v1.0.5 // indirect
github.com/stretchr/testify v1.8.0 // indirect
github.com/subosito/gotenv v1.3.0 // indirect
github.com/tebeka/strftime v0.1.5 // indirect
github.com/ugorji/go/codec v1.2.7 // indirect
go.uber.org/atomic v1.7.0 // indirect
go.uber.org/multierr v1.6.0 // indirect
golang.org/x/image v0.0.0-20190802002840-cff245a6509b // indirect
golang.org/x/oauth2 v0.0.0-20220411215720-9780585627b5 // indirect
golang.org/x/sys v0.0.0-20220520151302-bc2c85ada10a // indirect
golang.org/x/term v0.0.0-20210927222741-03fcf44c2211 // indirect
golang.org/x/text v0.3.7 // indirect
google.golang.org/appengine v1.6.7 // indirect
google.golang.org/protobuf v1.28.0 // indirect
gopkg.in/asn1-ber.v1 v1.0.0-20181015200546-f715ec2f112d // indirect
gopkg.in/ini.v1 v1.66.4 // indirect
gopkg.in/mgo.v2 v2.0.0-20190816093944-a6b53ec6cb22 // indirect
gopkg.in/yaml.v2 v2.4.0 // indirect
gopkg.in/yaml.v3 v3.0.1 // indirect
moul.io/http2curl v1.0.0 // indirect
xorm.io/builder v0.3.6 // indirect
xorm.io/core v0.7.2-0.20190928055935-90aeac8d08eb
```	

### 部署说明
1. 导入项目目录`models`下的 `sql/nft_api.sql` 文件至MySQL数据库
2. 项目目录`app/config` 以及 `backend/config`下存放配置文件，按照注释完成配置编辑 [`app`目录提供app接口服务， `backend`目录提供管理后台接口服务]
3. 配置文件说明：`_dev.yaml`表示开发环境、 `_test.yaml`表示测试环境、 `_prod.yaml` 表示生产环境
4. 通过项目根目录下 gitlab-ci.yml配置 编译api服务 并同步至服务器
5. 直接运行app接口服务
    ```
    cd app
    ```
    ```
    go run main.go -c config/app_prod.yaml
    ```
6. 直接运行管理后台接口服务
    ```
    cd backend
    ```
    ```
    go run main.go -c config/backend_prod.yaml
    ```
