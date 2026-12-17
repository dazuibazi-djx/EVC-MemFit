# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_admin_123456
- **Call ID**: 3KvUadTCJ3HhDzfGv3iiT0rizSB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=123456
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32888/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32888/login)
[info] request packet (275 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32888
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 30

username=admin&password=123456
[info] remote 127.0.0.1:32888 is open
[info] dns: 254ns, connect: 206.676µs, server: 5.184295ms, total: 16.484643ms
[info] response: HTTP/1.1 200 OK (body size: 12)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-3182667341.txt
[info] response packet [size:185] saved to /home/djx/yakit-projects/temp/http-response-1672109199.txt
[info] response packet (185 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:19:59 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 12

Login Failed
``````````

## STDERR

(empty)
