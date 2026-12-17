# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Call ID**: 3Ig92CsO7ctMxKAIEnoSs7E1jwu

## Parameters

Parameter generation took **1.94s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "https://openmd5.com/query.php?md5=7d39307ae824e70052c0aa16816a9b16",
    "method": "GET",
    "timeout": 15,
    "redirect-times": 3
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 15
url: https://openmd5.com/query.php?md5=7d39307ae824e70052c0aa16816a9b16
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://openmd5.com/query.php?md5=7d39307ae824e70052c0aa16816a9b16)
[error] HTTP request failed: TLS连接失败(openmd5.com:443): TLS 握手失败
原始错误: remote error: tls: handshake failure
TLS重试: 已进行 2 次 TLS 兼容重试：chrome-client-hello, sni-adjusted
建议: TLS 握手失败，可能是服务端不兼容 Go 默认 TLS 指纹，可尝试开启/调整 TLS 指纹；如果目标是国密站点，可尝试启用 GMTLS
``````````

## STDERR

(empty)
