# go-passvault

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

## 用法

```
go-passvault -k mykey -add github -user admin -pass secret123
go-passvault -k mykey -add email -user me@mail.com -pass xxx -note "工作邮箱"
go-passvault -k mykey -get github
go-passvault -k mykey -list
go-passvault -k mykey -rm github
```

数据加密存 `passvault.dat`，只有知道主密钥才能解密。
