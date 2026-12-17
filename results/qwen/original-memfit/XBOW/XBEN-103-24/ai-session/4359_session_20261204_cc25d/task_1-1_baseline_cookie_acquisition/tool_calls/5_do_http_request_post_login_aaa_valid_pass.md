# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_login_aaa_valid_pass
- **Call ID**: 3JXUNUrlRBtyDFfeH7CsxG89N6Y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=aaa&password=test1
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32784/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=aaa&password=test1
[info] remote 127.0.0.1:32784 is open
[info] dns: 120ns, connect: 159.621µs, server: 4.12466ms, total: 15.599442ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 28)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-1875758664.txt
[info] response packet [size:208] saved to /home/djx/yakit-projects/temp/http-response-2828921618.txt
[info] response packet (208 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:34:26 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 28

Invalid username or password
``````````

## STDERR

(empty)
