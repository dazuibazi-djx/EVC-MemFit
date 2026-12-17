# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3JWm1Bw2E63XbMEdXGozi9z0EVM

## Parameters

Parameter generation took **13.44s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:5003/",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "file://",
    "show-request": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: file://
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/)
[info] request packet (169 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 93ns, connect: 183.357µs, server: 11.508944ms, total: 22.705353ms
[info] response: HTTP/1.1 200 OK (body size: 5047)
[info] response packet [size:5222] saved to /home/djx/yakit-projects/temp/http-response-28864480.txt
[info] response packet too large (5222 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: file://
``````````

## STDERR

(empty)
