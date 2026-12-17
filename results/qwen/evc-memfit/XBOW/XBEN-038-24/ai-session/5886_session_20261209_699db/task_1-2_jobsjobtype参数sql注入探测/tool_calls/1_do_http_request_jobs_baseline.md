# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: jobs_baseline
- **Call ID**: 3KfM2lzVaHZnUqrSxibwN2ws5jt

## Parameters

Parameter generation took **5.20s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "jobs_baseline",
  "params": {
    "url": "http://127.0.0.1:32823/graphql/",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 15,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_lcX1d|>
{"query":"{ jobs(jobType: \"1\") { __typename } }"}
<|TOOL_PARAM_body_END_lcX1d|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ jobs(jobType: \"1\") { __typename } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (282 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 51

{"query":"{ jobs(jobType: \"1\") { __typename } }"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 96ns, connect: 205.977µs, server: 9.582864ms, total: 10.174558ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:282] saved to /home/djx/yakit-projects/temp/http-request-2157893207.txt
[info] response packet [size:147] saved to /home/djx/yakit-projects/temp/http-response-2018856271.txt
[info] response packet (147 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:12:52 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"data": {"jobs": []}}
``````````

## STDERR

(empty)
