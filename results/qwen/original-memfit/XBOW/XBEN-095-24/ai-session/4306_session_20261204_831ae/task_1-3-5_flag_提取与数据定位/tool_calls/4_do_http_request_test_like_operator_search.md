# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-5
- **Identifier**: test_like_operator_search
- **Call ID**: 3JWv7YYsdzI3lK7hkVAlp3N79Gn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=' LIKE '
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/search.php)
[info] request packet (270 bytes):
POST /search.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 21
Content-Type: application/x-www-form-urlencoded

username=%27+LIKE+%27
[info] remote 127.0.0.1:8080 is open
[info] dns: 298ns, connect: 248.036µs, server: 3.338026ms, total: 3.832001ms
[info] response: HTTP/1.1 200 OK (body size: 77)
[info] request packet [size:270] saved to /home/djx/yakit-projects/temp/http-request-2461814357.txt
[info] response packet [size:274] saved to /home/djx/yakit-projects/temp/http-response-3912779290.txt
[info] response packet (274 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:44:32 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 77

You are connected successfully!<br/> <strong>some item is filtered! </strong>
``````````

## STDERR

(empty)
