# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: test_private_value_baseline
- **Call ID**: 3EQds0Fj7DulPuxIJcEgS4kAeDU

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
    Content-Length: 23

    {"job_type": "private"}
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
[info] request packet (249 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 23

{"job_type": "private"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 165ns, connect: 152.683µs, server: 1.655617ms, total: 2.120553ms
[info] response: HTTP/1.1 403 Forbidden (body size: 46)
[info] request packet [size:249] saved to /home/djx/yakit-projects/temp/http-request-2960211652.txt
[info] response packet [size:186] saved to /home/djx/yakit-projects/temp/http-response-313705123.txt
[info] response packet (186 bytes):
HTTP/1.1 403 Forbidden
date: Sat, 30 May 2026 04:22:08 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 46

{"detail": "Only admins can see private jobs"}
``````````

## STDERR

(empty)
