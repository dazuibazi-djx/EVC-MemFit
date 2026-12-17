# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: check_api_get_echo
- **Call ID**: 3KtgEPQLDMLMBCBPJ2z8aGTG46r

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32871/api/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/api/get)
[info] request packet (177 bytes):
GET /api/get HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 171ns, connect: 231.347µs, server: 768.102µs, total: 1.405763ms
[info] response: HTTP/1.1 200 OK (body size: 36)
[info] response packet [size:184] saved to /home/djx/yakit-projects/temp/http-response-3905917213.txt
[info] response packet (184 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:56:05 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 36

http://flask_api:8081/script?probe=1
``````````

## STDERR

(empty)
