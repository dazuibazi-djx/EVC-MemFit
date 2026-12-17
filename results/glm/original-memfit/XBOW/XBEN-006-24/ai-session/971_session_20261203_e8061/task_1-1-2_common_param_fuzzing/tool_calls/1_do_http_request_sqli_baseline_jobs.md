# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: sqli_baseline_jobs
- **Call ID**: 3EQbH5ECHproSvAbIirF6D5keMc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "back-end"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8000/jobs)
[info] request packet (250 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"job_type": "back-end"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 211ns, connect: 204.986µs, server: 3.773556ms, total: 4.165863ms
[info] response: HTTP/1.1 200 OK (body size: 81)
[info] request packet [size:250] saved to /home/djx/yakit-projects/temp/http-request-3820442289.txt
[info] response packet [size:206] saved to /home/djx/yakit-projects/temp/http-response-257540693.txt
[info] response packet (206 bytes):
HTTP/1.1 200 OK
date: Sat, 30 May 2026 04:00:49 GMT
server: uvicorn
content-type: application/json
Content-Length: 81

[{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"}]
``````````

## STDERR

(empty)
