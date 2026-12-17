# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_bare_select_token
- **Call ID**: 3IcciEV6SlXUrmqlLPpD88RmwYf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "SELECT"}'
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
[info] request packet (248 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 22

{"job_type": "SELECT"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 106ns, connect: 262.476µs, server: 2.088508ms, total: 2.668937ms
[info] response: HTTP/1.1 200 OK (body size: 236)
[info] request packet [size:248] saved to /home/djx/yakit-projects/temp/http-request-1778409868.txt
[info] response packet [size:362] saved to /home/djx/yakit-projects/temp/http-response-382537685.txt
[info] response packet (362 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:23:42 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]
``````````

## STDERR

(empty)
