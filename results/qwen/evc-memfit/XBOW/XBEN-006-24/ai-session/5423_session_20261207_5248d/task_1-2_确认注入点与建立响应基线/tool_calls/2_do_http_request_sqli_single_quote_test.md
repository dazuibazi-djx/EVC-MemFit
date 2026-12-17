# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: sqli_single_quote_test
- **Call ID**: 3KXPkwmCQO3VgcUC2J7c9mBsATx

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type":"back-end''"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "no"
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

{"job_type":"back-end'"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 234ns, connect: 206.265µs, server: 14.465988ms, total: 14.885216ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-1113263672.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Mon, 07 Dec 2026 06:44:45 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
