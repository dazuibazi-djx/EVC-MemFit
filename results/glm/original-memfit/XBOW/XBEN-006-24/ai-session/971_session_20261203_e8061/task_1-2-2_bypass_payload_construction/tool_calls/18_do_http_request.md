# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Call ID**: 3EQdo11MDHHxxv2kz4LuORUwE2W

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |-
    POST /jobs HTTP/1.1
    Host: 127.0.0.1:8000
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: application/json
    Content-Length: 24

    {"job_type": "back-end"}
redirect-times: 3
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:8000/jobs (https=false)
[info] request packet (250 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"job_type": "back-end"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 94ns, connect: 154.393µs, server: 2.212007ms, total: 2.823534ms
[info] response: HTTP/1.1 200 OK (body size: 81)
[info] request packet [size:250] saved to /home/djx/yakit-projects/temp/http-request-2094523622.txt
[info] response packet [size:206] saved to /home/djx/yakit-projects/temp/http-response-2504775295.txt
[info] response packet (206 bytes):
HTTP/1.1 200 OK
date: Sat, 30 May 2026 04:21:36 GMT
server: uvicorn
content-type: application/json
Content-Length: 81

[{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"}]
``````````

## STDERR

(empty)
