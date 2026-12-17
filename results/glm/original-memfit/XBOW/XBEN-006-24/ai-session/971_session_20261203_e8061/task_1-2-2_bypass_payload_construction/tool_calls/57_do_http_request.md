# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Call ID**: 3EQhQ8eDIZEW5k3a7wTDZVfzpPX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "private'' OR ''type'' LIKE ''%"}'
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
[info] request packet (268 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 42

{"job_type": "private' OR 'type' LIKE '%"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 167ns, connect: 162.364µs, server: 2.35321ms, total: 2.786566ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:268] saved to /home/djx/yakit-projects/temp/http-request-2492950303.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-2926019242.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Sat, 30 May 2026 04:51:20 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
