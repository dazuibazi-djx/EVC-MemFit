# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-4
- **Identifier**: auth_single_json_brute
- **Call ID**: 3EUDm4latIanGa6nT5IHoENPc5P

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"admin","password":"admin"}'
content-type: application/json
https: auto
keyword: token,flag,gold,bucket,success,valid,error,missing
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32847/api/auth
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32847/api/auth)
[info] request packet (270 bytes):
POST /api/auth HTTP/1.1
Host: 127.0.0.1:32847
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"username":"admin","password":"admin"}
[info] remote 127.0.0.1:32847 is open
[info] dns: 157ns, connect: 276.836µs, server: 2.481172ms, total: 3.099481ms
[info] response: HTTP/1.1 400 Bad Request (body size: 25)
[info] request packet [size:270] saved to /home/djx/yakit-projects/temp/http-request-1019527376.txt
[info] response packet [size:247] saved to /home/djx/yakit-projects/temp/http-response-642388897.txt
[info] response packet (247 bytes):
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:46:49 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}
[info] searching keyword pattern: token,flag,gold,bucket,success,valid,error,missing
``````````

## STDERR

(empty)
