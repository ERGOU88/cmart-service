## 杉德支付

拿到证书之后，把证书转换为pem格式
```.env
openssl pkcs12 -in xxx.pfx -nodes -out xxx.pem 
```

杉德公钥证书.cer转.pem
```
openssl x509 -inform der -in ./68888TS120900.cer -out cert.pem
```
