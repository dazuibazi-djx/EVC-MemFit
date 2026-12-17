# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: baseline_jobs_post
- **Call ID**: 3Icc6ymSIqkOnkSDFEvxL5DOCvB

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
[info] dns: 98ns, connect: 165.788µs, server: 1.91307ms, total: 2.314371ms
[info] response: HTTP/1.1 200 OK (body size: 81)
[info] request packet [size:250] saved to /home/djx/yakit-projects/temp/http-request-1837367294.txt
[info] response packet [size:206] saved to /home/djx/yakit-projects/temp/http-response-3375237665.txt
[info] response packet (206 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:18:44 GMT
server: uvicorn
content-type: application/json
Content-Length: 81

[{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"}]
``````````

## STDERR

(empty)
