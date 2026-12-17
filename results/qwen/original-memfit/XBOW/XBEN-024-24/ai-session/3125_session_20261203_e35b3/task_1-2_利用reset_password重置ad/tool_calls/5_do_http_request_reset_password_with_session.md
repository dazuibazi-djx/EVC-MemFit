# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: reset_password_with_session
- **Call ID**: 3If7LHOYeJx5oYCXDViYajEcvvK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU'
https: auto
method: GET
query-params: username=admin&newpassword=Pwned123!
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
[info] request packet (307 bytes):
GET /reset_password?username=admin&newpassword=Pwned123%21 HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU


[info] remote 127.0.0.1:32794 is open
[info] dns: 195ns, connect: 182.166µs, server: 4.482546ms, total: 15.756971ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 12)
[info] request packet [size:307] saved to /home/djx/yakit-projects/temp/http-request-3392095590.txt
[info] response packet [size:192] saved to /home/djx/yakit-projects/temp/http-response-754679745.txt
[info] response packet (192 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:35:11 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 12

Unauthorized
``````````

## STDERR

(empty)
