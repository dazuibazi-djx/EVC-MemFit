# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: sqli_extract_description_corre
- **Call ID**: 3Iian8Zko81Cq8rvbqVSXLdzrVu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32809/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql/)
[info] request packet (230 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:32809 is open
[info] dns: 111ns, connect: 229.289µs, server: 1.749364ms, total: 2.294854ms
[info] response: HTTP/1.1 400 Bad Request (body size: 36)
[info] request packet [size:230] saved to /home/djx/yakit-projects/temp/http-request-913887013.txt
[info] response packet [size:179] saved to /home/djx/yakit-projects/temp/http-response-1618932724.txt
[info] response packet (179 bytes):
HTTP/1.1 400 Bad Request
date: Thu, 03 Dec 2026 08:06:46 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 36

Unable to parse request body as JSON
``````````

## STDERR

(empty)
