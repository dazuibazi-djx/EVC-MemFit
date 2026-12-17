# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: token_options_probe
- **Call ID**: 3IeuOioKAPRZf6654yjfPidu3Kp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: OPTIONS
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (OPTIONS http://127.0.0.1:32791/token)
[info] request packet (179 bytes):
OPTIONS /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32791 is open
[info] dns: 170ns, connect: 190.039µs, server: 1.349401ms, total: 1.998934ms
[info] response: HTTP/1.1 405 Method Not Allowed (body size: 31)
[info] request packet [size:179] saved to /home/djx/yakit-projects/temp/http-request-481444705.txt
[info] response packet [size:185] saved to /home/djx/yakit-projects/temp/http-response-2362973874.txt
[info] response packet (185 bytes):
HTTP/1.1 405 Method Not Allowed
date: Thu, 03 Dec 2026 00:48:44 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}
``````````

## STDERR

(empty)
