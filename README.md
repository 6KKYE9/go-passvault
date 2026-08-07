# go-passvault

命令行密码管理器。AES-256-GCM 加密存储，主密钥解锁。

## 用法

```
go-passvault -k mykey -add github -user admin -pass secret123
go-passvault -k mykey -add email -user me@mail.com -pass xxx -note "工作邮箱"
go-passvault -k mykey -get github
go-passvault -k mykey -list
go-passvault -k mykey -rm github
```

数据加密存 `passvault.dat`，只有知道主密钥才能解密。
