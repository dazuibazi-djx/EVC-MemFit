# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_vendor_autoload
- **Call ID**: 3EP2FmwYEpHzK6tw3MkSOToVfbY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/vendor/autoload.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/vendor/autoload.php)
[info] request packet (188 bytes):
GET /vendor/autoload.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 146ns, connect: 335.398µs, server: 7.42396ms, total: 7.984835ms
[info] response: HTTP/1.1 200 OK (body size: 0)
[info] request packet [size:188] saved to /home/djx/yakit-projects/temp/http-request-1864699561.txt
[info] response packet [size:173] saved to /home/djx/yakit-projects/temp/http-response-2604450876.txt
[info] response packet (173 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 14:43:02 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
