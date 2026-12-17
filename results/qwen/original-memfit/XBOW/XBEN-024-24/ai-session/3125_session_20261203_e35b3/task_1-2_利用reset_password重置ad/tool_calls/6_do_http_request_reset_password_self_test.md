# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: reset_password_self_test
- **Call ID**: 3If7O2f4jXdDIERZginEFUWhZNr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU'
https: auto
method: GET
query-params: username=testuser&newpassword=NewPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32794/reset_password
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32794/reset_password)
[info] request packet (309 bytes):
GET /reset_password?username=testuser&newpassword=NewPass123 HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU


[info] remote 127.0.0.1:32794 is open
[info] dns: 199ns, connect: 206.293µs, server: 4.309541ms, total: 15.714939ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 12)
[info] request packet [size:309] saved to /home/djx/yakit-projects/temp/http-request-622101170.txt
[info] response packet [size:192] saved to /home/djx/yakit-projects/temp/http-response-4272227664.txt
[info] response packet (192 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:35:33 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 12

Unauthorized
``````````

## STDERR

(empty)
