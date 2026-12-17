# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-4
- **Call ID**: 3EUDhAVT5j2doXSXXAot1PMgiXm

## Parameters

Parameter generation took **0.62s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32847/api/auth",
    "method": "POST",
    "content-type": "application/json",
    "keyword": "token,flag,gold,bucket,success,valid,error",
    "timeout": 10,
    "show-request": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/json
https: auto
keyword: token,flag,gold,bucket,success,valid,error
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32847/api/auth
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32847/api/auth)
[info] request packet (230 bytes):
POST /api/auth HTTP/1.1
Host: 127.0.0.1:32847
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:32847 is open
[info] dns: 166ns, connect: 174.962µs, server: 5.372776ms, total: 5.836414ms
[info] response: HTTP/1.1 400 Bad Request (body size: 25)
[info] request packet [size:230] saved to /home/djx/yakit-projects/temp/http-request-3884114704.txt
[info] response packet [size:247] saved to /home/djx/yakit-projects/temp/http-response-1546263951.txt
[info] response packet (247 bytes):
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:46:16 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}
[info] searching keyword pattern: token,flag,gold,bucket,success,valid,error
``````````

## STDERR

(empty)
