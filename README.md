# Edayun-sdk-golang

易达云 OpenAPI 基础 Go SDK：鉴权头、签名与 `Do` / `DoRaw`。业务 path 与字段由调用方组织。

## 安装

```shell
go get github.com/lascyb/Edayun-sdk-golang@v0.1.0
```

## 鉴权

- `Authorization`: Bearer token
- `appKey`
- `timestamp`: 毫秒
- `sign`: `md5Hex(body + "." + appSecret)`（小写）

默认 BaseURL：`https://saas.edayun.cn/saas-service/openapi/microService`  
沙盒：`WithBaseURL(BaseURLSandbox)`

## 示例

```go
c, err := edayun.NewClient(accessToken, appKey, appSecret)
if err != nil {
    return err
}
var resp map[string]any
err = c.Do(ctx, "/webApi/order/v1/listOrderPage", map[string]any{
    "pageNum": 1, "pageSize": 100,
}, &resp)
```

`DoRaw` 内对网络错误与 HTTP 429/5xx 做指数退避重试；每次重试重新签名。
