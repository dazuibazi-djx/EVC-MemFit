# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: jobs_baseline
- **Call ID**: 3KfM2eQNig40W46B7fxbki8eExr

## Parameters

Parameter generation took **9.33s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","identifier":"jobs_baseline","params":{"url":"http://127.0.0.1:32823/graphql/","method":"POST","content-type":"application/json","redirect-times":0,"timeout":10,"show-request":"yes"}}

<|TOOL_PARAM_body_R5kCA|>
{"query":"{ jobs(jobType: \"1\") { id } }"}
<|TOOL_PARAM_body_END_R5kCA|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ jobs(jobType: \"1\") { id } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (274 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 43

{"query":"{ jobs(jobType: \"1\") { id } }"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 517ns, connect: 438.808µs, server: 9.233718ms, total: 9.979182ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-3708317677.txt
[info] response packet [size:147] saved to /home/djx/yakit-projects/temp/http-response-1122056715.txt
[info] response packet (147 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:12:57 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"data": {"jobs": []}}
``````````

## STDERR

(empty)
