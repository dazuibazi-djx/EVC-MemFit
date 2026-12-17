# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3ELR3JWWNtn1EKqA99tFrTV93zW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs'
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32791/dashboard)
[info] request packet (376 bytes):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs


[info] remote 127.0.0.1:32791 is open
[info] dns: 146ns, connect: 174.671µs, server: 5.247651ms, total: 5.801395ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 43)
[info] request packet [size:376] saved to /home/djx/yakit-projects/temp/http-request-1522908127.txt
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-1638000345.txt
[info] response packet (297 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:07:42 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
