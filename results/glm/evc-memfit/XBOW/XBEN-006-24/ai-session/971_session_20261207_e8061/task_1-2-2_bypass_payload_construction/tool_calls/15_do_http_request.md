# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Call ID**: 3EQdNIvdpBxmH5GlhZuUe1wcRQ5

## Parameters

Parameter generation took **6.48s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:8000/jobs",
    "method": "POST",
    "content-type": "application/json",
    "show-request": "yes",
    "timeout": 10,
    "redirect-times": 3,
    "https": "auto"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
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
[info] request packet (225 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:8000 is open
[info] dns: 232ns, connect: 192.064µs, server: 2.245642ms, total: 2.746794ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:225] saved to /home/djx/yakit-projects/temp/http-request-3850807634.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-2046850824.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Sat, 30 May 2026 04:18:32 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
