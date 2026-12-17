# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Identifier**: hidden_is_admin_param
- **Call ID**: 3KY1wKGXBRJFUJAVXFPwjiDx6L9

## Parameters

Parameter generation took **6.19s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "hidden_is_admin_param",
  "params": {
    "https": "auto",
    "method": "POST",
    "post-params": "username=admin&password=1&is_admin=true",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32797/index.php"
  },
  "call_expectations": "~2s, expect 302+creds cookie with is_admin ignored (server only serializes username+password); confirm hidden params have no effect"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=1&is_admin=true
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32797/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32797/index.php)
[info] request packet (288 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32797
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

username=admin&password=1&is_admin=true
[info] remote 127.0.0.1:32797 is open
[info] dns: 140ns, connect: 177.868µs, server: 1.393261ms, total: 2.117074ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:288] saved to /home/djx/yakit-projects/temp/http-request-3692366567.txt
[info] response packet [size:295] saved to /home/djx/yakit-projects/temp/http-response-1925889948.txt
[info] response packet (295 bytes):
HTTP/1.1 302 Found
Date: Tue, 08 Dec 2026 11:58:53 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjE6IjEiO30%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
