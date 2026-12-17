# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: trigger_flask_error_debug
- **Call ID**: 3JOHUvOE6DLWF9811JPLsqS9XZM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{{invalid_json'
content-type: application/json
https: "no"
method: POST
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32769/api/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32769/api/set)
[info] request packet (244 bytes):
POST /api/set HTTP/1.1
Host: 127.0.0.1:32769
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 14

{{invalid_json
[info] remote 127.0.0.1:32769 is open
[info] dns: 208ns, connect: 191.081µs, server: 939.46µs, total: 1.798937ms
[info] response: HTTP/1.1 400 Bad Request (body size: 15)
[info] response packet [size:172] saved to /home/djx/yakit-projects/temp/http-response-4143113567.txt
[info] response packet (172 bytes):
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:20:14 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 15

Invalid request
``````````

## STDERR

(empty)
