# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: ajax_export_test
- **Call ID**: 3Kd5JuKXErteNfbWYwcKK7VSJJH

## Parameters

Parameter generation took **2.50s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "ajax_export_test",
  "params": {
    "url": "http://127.0.0.1:32818/wp-admin/admin-ajax.php",
    "method": "POST",
    "post-params": "action=export",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~2s, success when response body is NOT '0' (0 means no handler registered); any other response (JSON error, HTML, file path) confirms midi-synth export action exists"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: action=export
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
[info] request packet (276 bytes):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32818
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 13
Content-Type: application/x-www-form-urlencoded

action=export
[info] remote 127.0.0.1:32818 is open
[info] dns: 87ns, connect: 186.738µs, server: 31.369865ms, total: 32.429235ms
[info] response: HTTP/1.1 400 Bad Request (body size: 1)
[info] response packet [size:473] saved to /home/djx/yakit-projects/temp/http-response-1965621092.txt
[info] response packet (473 bytes):
HTTP/1.1 400 Bad Request
Date: Wed, 09 Dec 2026 06:55:49 GMT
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
