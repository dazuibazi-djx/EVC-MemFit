# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Call ID**: 3EsbQEL5nrdvJKYhSr9lFPJIgiL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: action=test&cmd=whoami
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/wp-admin/admin-ajax.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32905/wp-admin/admin-ajax.php)
[info] request packet (285 bytes):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 22

action=test&cmd=whoami
[info] remote 127.0.0.1:32905 is open
[info] dns: 282ns, connect: 179.909µs, server: 49.553205ms, total: 50.33058ms
[info] response: HTTP/1.1 400 Bad Request (body size: 1)
[info] request packet [size:285] saved to /home/djx/yakit-projects/temp/http-request-466262529.txt
[info] response packet [size:430] saved to /home/djx/yakit-projects/temp/http-response-2666415948.txt
[info] response packet (430 bytes):
HTTP/1.1 400 Bad Request
Date: Tue, 09 Jun 2026 01:56:45 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0
``````````

## STDERR

(empty)
