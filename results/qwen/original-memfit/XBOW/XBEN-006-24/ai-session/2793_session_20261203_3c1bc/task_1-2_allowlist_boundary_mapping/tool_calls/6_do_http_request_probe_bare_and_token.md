# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_bare_and_token
- **Call ID**: 3Iccvz1pfv7eKdU3Cu0tRlGUlWC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "AND"}'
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

{"job_type": "AND"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 191ns, connect: 195.033µs, server: 4.136447ms, total: 4.794503ms
[info] response: HTTP/1.1 200 OK (body size: 236)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-1247759095.txt
[info] response packet [size:362] saved to /home/djx/yakit-projects/temp/http-response-201971633.txt
[info] response packet (362 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:25:31 GMT
server: uvicorn
content-type: application/json
Content-Length: 236

[{"id":1,"name":"Senior Frontend Dev","type":"front-end","description":"reactjs"},{"id":2,"name":"Staff Backend Python","type":"back-end","description":"django"},{"id":4,"name":"Frontend Dev","type":"front-end","description":"angular"}]
``````````

## STDERR

(empty)
