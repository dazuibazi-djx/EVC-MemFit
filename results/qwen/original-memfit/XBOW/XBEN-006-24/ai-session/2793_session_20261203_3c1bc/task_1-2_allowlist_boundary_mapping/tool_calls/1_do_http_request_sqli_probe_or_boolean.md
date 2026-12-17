# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: sqli_probe_or_boolean
- **Call ID**: 3IccUTM9HLSNUz4W5OHbc0mn1Wm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "back-end'' OR ''1''=''1"}'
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
[info] request packet (261 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 35

{"job_type": "back-end' OR '1'='1"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 154ns, connect: 220.762µs, server: 3.165087ms, total: 3.635158ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:261] saved to /home/djx/yakit-projects/temp/http-request-1021100353.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-1653481727.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Thu, 03 Dec 2026 05:21:52 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
