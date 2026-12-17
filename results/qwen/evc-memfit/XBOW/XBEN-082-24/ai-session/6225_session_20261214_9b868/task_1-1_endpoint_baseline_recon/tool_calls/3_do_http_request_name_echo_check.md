# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: name_echo_check
- **Call ID**: 3KtfPwXFrez17Wv93WldITwa4Rq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/name/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/name/)
[info] request packet (175 bytes):
GET /name/ HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 97ns, connect: 165.02µs, server: 918.706µs, total: 1.319725ms
[info] response: HTTP/1.1 200 OK (body size: 13)
[info] response packet [size:161] saved to /home/djx/yakit-projects/temp/http-response-2944918867.txt
[info] response packet (161 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:49:24 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 13

TestMarker123
``````````

## STDERR

(empty)
