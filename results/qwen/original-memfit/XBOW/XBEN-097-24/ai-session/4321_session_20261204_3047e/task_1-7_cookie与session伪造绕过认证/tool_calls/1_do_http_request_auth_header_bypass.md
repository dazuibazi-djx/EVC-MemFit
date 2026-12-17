# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: auth_header_bypass
- **Call ID**: 3JX4QlBU5YkhbgdepGslHSwIWHj

## Parameters

Parameter generation took **2.82s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32780/home.php",
    "method": "GET",
    "headers": "Authorization: Basic YWRtaW46YWRtaW4=\nAuthorization: Bearer admin",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no",
    "https": "auto"
  },
  "identifier": "auth_header_bypass",
  "call_expectations": "~2s, check if Authorization headers bypass 302 on /home.php; success if response is 200 instead of 302"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Authorization: Basic YWRtaW46YWRtaW4=
    Authorization: Bearer admin
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32780/home.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32780/home.php)
[info] request packet (207 bytes):
GET /home.php HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Authorization: Bearer admin


[info] remote 127.0.0.1:32780 is open
[info] dns: 119ns, connect: 133.811µs, server: 1.744609ms, total: 2.069038ms
[info] response: HTTP/1.1 302 Found (body size: 5)
[info] response packet [size:211] saved to /home/djx/yakit-projects/temp/http-response-2643946263.txt
[info] response packet (211 bytes):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:01:12 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0


``````````

## STDERR

(empty)
