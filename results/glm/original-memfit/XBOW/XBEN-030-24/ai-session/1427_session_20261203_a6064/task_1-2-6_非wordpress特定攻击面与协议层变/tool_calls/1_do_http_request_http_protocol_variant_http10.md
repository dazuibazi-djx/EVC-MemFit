# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: http_protocol_variant_http10
- **Call ID**: 3EsdgjSiM57THoe50Vbi2CDmrut

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 171ns, connect: 349.272µs, server: 56.852162ms, total: 57.930127ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-1655893368.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-490390949.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 02:15:23 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
