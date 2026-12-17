# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: http_protocol_variant_malforme
- **Call ID**: 3EsdupiydVCLxz4zx5FlLyqh0x7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: "GET /?cmd=whoami HTTP/1.1\r\nHost: 127.0.0.1:32905\r\n\r\n"
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32905/?cmd=whoami (https=false)
[info] request packet (52 bytes):
GET /?cmd=whoami HTTP/1.1
Host: 127.0.0.1:32905


[info] remote 127.0.0.1:32905 is open
[info] dns: 92ns, connect: 288.637µs, server: 40.106719ms, total: 41.23228ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:52] saved to /home/djx/yakit-projects/temp/http-request-3034683784.txt
[info] response packet [size:254] saved to /home/djx/yakit-projects/temp/http-response-2974330666.txt
[info] response packet (254 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 02:17:15 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?cmd=whoami
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
