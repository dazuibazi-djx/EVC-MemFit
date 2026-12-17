# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: cmd_injection_semicolon_id
- **Call ID**: 3EcEWn8WFMUnUNa63T1ZGssvKu7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=;id
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32862/name/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32862/name/set)
[info] request packet (189 bytes):
GET /name/set?name=%3Bid HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32862 is open
[info] dns: 555ns, connect: 1.015756ms, server: 409.288µs, total: 1.85451ms
[info] response: HTTP/1.1 200 OK (body size: 20)
[info] response packet [size:168] saved to /home/djx/yakit-projects/temp/http-response-3359423306.txt
[info] response packet (168 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:51:32 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 20

Hostname set to: ;id
``````````

## STDERR

(empty)
