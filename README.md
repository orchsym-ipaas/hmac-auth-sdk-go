# HMAC认证SDK使用说明

Go版本的SDK，用于生成Orchsym API Gateway HMAC 认证所需的请求头。

### HMAC简介

* hmac是Hashing for Message Authentication的简写，可以用来保证数据的完整，客户端把内容通过散列/哈希算法算出一个摘要，并把算法和内容以及摘要传送给服务端，服务端按照这个算法也算一遍，和摘要比一下如果一样就认为内容是完整的，如果不一样就认为内容被篡改了。


### 方法说明

#### GenerateRequestHeaders(username, secret, requestMethod, urlStr string)

描述：根据给定请求信息以及HMAC用户名、秘钥，生成HMAC认证所需的请求头。

参数：

- username: HMAC 认证用户名
- secret: HMAC 认证秘钥
- request_method: 请求方法
- url: 请求完整路径，比如: `http://www.example.com/a/b/c?type=1`


返回:

```
{
  'Content-md5': '98mUgq1pd7snmumXmFAtLQ==',
  'Authorization': 'hmac username="user_tom",algorithm="hmac-sha256",headers="X-Date Content-md5 request-line",signature="Pzsm3qYCnnuq+ZKz7rJ84Gl83ZRM/Sb6RQ2XiUPZWxc="',
  'X-Date': 'Sun, 26 Apr 2020 06:56:08 GMT'
}
```

### 使用示例

测试调用前，修改以下参数：
- username: HMAC 认证用户名
- secret: HMAC 认证秘钥
- method: 请求方法
- urlStr: 请求完整路径，比如: http://www.example.com/a/b/c?type=1

```
$ go run gateway_hmac.go
```