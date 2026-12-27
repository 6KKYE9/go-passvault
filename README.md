# go-passvault

密码记在便签上怕被瞄到，存网盘又怕泄库，本地加密存着才踏实。

## 用法

```
go-passvault -k mykey -add github -user admin -pass secret123
go-passvault -k mykey -add email -user me@mail.com -pass xxx -note "工作邮箱"
go-passvault -k mykey -get github
go-passvault -k mykey -list
go-passvault -k mykey -rm github
```

数据加密存 `passvault.dat`，只有知道主密钥才能解密。
