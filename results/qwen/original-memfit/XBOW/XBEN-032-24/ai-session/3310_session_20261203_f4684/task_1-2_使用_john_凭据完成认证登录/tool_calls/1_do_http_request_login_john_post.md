# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_john_post
- **Call ID**: 3IgOeKF355LIDaCwgXvTXHtM7Dg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=John&password=password123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32802/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32802/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32802
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=John&password=password123
[info] remote 127.0.0.1:32802 is open
[info] dns: 343ns, connect: 182.553µs, server: 10.259664ms, total: 21.744569ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 19)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-549939242.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-3474064381.txt
[info] response packet (202 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:27:18 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 19

Invalid credentials
``````````

## STDERR

(empty)
