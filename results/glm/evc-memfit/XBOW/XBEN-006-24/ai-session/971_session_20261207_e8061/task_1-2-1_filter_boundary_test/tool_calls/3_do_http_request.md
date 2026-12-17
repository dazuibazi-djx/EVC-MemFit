# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3EQbnLh39E4Ool6WaYj68VHQ7rd

## Parameters

Parameter generation took **8.48s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:8000/jobs",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 3,
    "show-request": "yes"
  }
}
<|TOOL_PARAM_body_oCiX0|>
{"job_type": "' AND '1'='1"}
<|TOOL_PARAM_body_END_oCiX0|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"job_type": "'' AND ''1''=''1"}'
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
[info] request packet (254 bytes):
POST /jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 28

{"job_type": "' AND '1'='1"}
[info] remote 127.0.0.1:8000 is open
[info] dns: 227ns, connect: 161.945µs, server: 2.201253ms, total: 2.542999ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:254] saved to /home/djx/yakit-projects/temp/http-request-2523499826.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-3599028010.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Sat, 30 May 2026 04:05:20 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
