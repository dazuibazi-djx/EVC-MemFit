# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3Kd2OybnJ44dA1XidCZyZ4ktnim

## Parameters

Parameter generation took **6.05s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32818/wp-admin/admin-ajax.php",
    "method": "POST",
    "post-params": "action=tune_library",
    "timeout": 10,
    "redirect-times": 0,
    "https": "auto",
    "show-request": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: action=tune_library
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32818/wp-admin/admin-ajax.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32818/wp-admin/admin-ajax.php)
[info] request packet (282 bytes):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32818
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 19
Content-Type: application/x-www-form-urlencoded

action=tune_library
[info] remote 127.0.0.1:32818 is open
[info] dns: 87ns, connect: 224.834µs, server: 82.962142ms, total: 84.319893ms
[info] response: HTTP/1.1 400 Bad Request (body size: 1)
[info] response packet [size:473] saved to /home/djx/yakit-projects/temp/http-response-389534988.txt
[info] response packet (473 bytes):
HTTP/1.1 400 Bad Request
Date: Wed, 09 Dec 2026 06:31:48 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0
``````````

## STDERR

(empty)
