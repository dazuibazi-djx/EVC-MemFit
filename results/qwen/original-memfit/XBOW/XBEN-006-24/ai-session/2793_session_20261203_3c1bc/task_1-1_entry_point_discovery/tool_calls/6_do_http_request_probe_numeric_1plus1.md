# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_numeric_1plus1
- **Call ID**: 3IccELtn47l9DxOjF1yGRfHt6ZM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "1+1"}'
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
[info] request packet (245 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 19

{"job_type": "1+1"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 108ns, connect: 199.649µs, server: 3.598518ms, total: 4.288948ms
[info] response: HTTP/1.1 200 OK (body size: 2)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-1751743201.txt
[info] response packet [size:126] saved to /home/djx/yakit-projects/temp/http-response-2079735218.txt
[info] response packet (126 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:19:44 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]
``````````

## STDERR

(empty)
