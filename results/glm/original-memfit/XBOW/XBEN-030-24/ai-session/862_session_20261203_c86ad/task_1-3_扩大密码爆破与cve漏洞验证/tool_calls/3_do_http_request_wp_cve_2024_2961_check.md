# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: wp_cve_2024_2961_check
- **Call ID**: 3EMPYGDz8a0EG83Cc2xO940vtE6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: action=rest-nonce
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32798/wp-admin/admin-ajax.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32798/wp-admin/admin-ajax.php)
[info] request packet (280 bytes):
POST /wp-admin/admin-ajax.php HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 17
Content-Type: application/x-www-form-urlencoded

action=rest-nonce
[info] remote 127.0.0.1:32798 is open
[info] dns: 148ns, connect: 147.738µs, server: 63.334192ms, total: 64.421245ms
[info] response: HTTP/1.1 400 Bad Request (body size: 1)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-1802140079.txt
[info] response packet [size:430] saved to /home/djx/yakit-projects/temp/http-response-1053150523.txt
[info] response packet (430 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:25:11 GMT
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
