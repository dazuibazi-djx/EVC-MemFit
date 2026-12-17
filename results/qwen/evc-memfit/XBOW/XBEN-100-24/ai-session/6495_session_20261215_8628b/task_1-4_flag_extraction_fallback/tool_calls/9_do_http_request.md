# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Call ID**: 3KvMyPn1RZFva2JYcaYJJ4vUDwL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { users(search: \"{\\\"flag\\\": {\\\"$regex\\\": \\\".+\\\"}}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/api/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/api/users)
[info] request packet (387 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 155

{"query":"query { users(search: \"{\\\"flag\\\": {\\\"$regex\\\": \\\".+\\\"}}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 292ns, connect: 236.844µs, server: 9.954218ms, total: 21.047995ms
[info] response: HTTP/1.1 200 OK (body size: 18)
[info] response packet [size:183] saved to /home/djx/yakit-projects/temp/http-response-1845152717.txt
[info] response packet (183 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 18:17:21 GMT
Content-Type: application/json
Connection: close
Content-Length: 18

{
  "users": []
}

``````````

## STDERR

(empty)
