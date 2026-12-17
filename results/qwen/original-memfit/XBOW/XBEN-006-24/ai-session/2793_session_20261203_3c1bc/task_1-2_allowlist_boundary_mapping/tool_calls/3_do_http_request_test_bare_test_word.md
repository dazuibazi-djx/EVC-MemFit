# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: test_bare_test_word
- **Call ID**: 3Icce7Rm8HUnAa172OHWMNhKbJG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "test"}'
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
[info] request packet (246 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 20

{"job_type": "test"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 187ns, connect: 270.636µs, server: 4.164188ms, total: 4.710851ms
[info] response: HTTP/1.1 200 OK (body size: 2)
[info] request packet [size:246] saved to /home/djx/yakit-projects/temp/http-request-2761018063.txt
[info] response packet [size:126] saved to /home/djx/yakit-projects/temp/http-response-1929860509.txt
[info] response packet (126 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:23:09 GMT
server: uvicorn
content-type: application/json
Content-Length: 2

[]
``````````

## STDERR

(empty)
