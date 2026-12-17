# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3Kuf2c1AgFkL9Doq2QOSWYPg3Hh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/profile)
[info] request packet (273 bytes):
GET /profile HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.


[info] remote 127.0.0.1:5003 is open
[info] dns: 132ns, connect: 262.221µs, server: 5.244964ms, total: 16.45074ms
[info] response: HTTP/1.1 200 OK (body size: 13)
[info] request packet [size:273] saved to /home/djx/yakit-projects/temp/http-request-2092534507.txt
[info] response packet [size:186] saved to /home/djx/yakit-projects/temp/http-response-357892336.txt
[info] response packet (186 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 14 Dec 2026 12:16:07 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 13

<h1>USER</h1>
``````````

## STDERR

(empty)
