# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: wordpress_xmlrpc_probe
- **Call ID**: 3EsZx6RnbdmlXoMImXWntksIHur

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
url: http://127.0.0.1:32905/xmlrpc.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/xmlrpc.php)
[info] request packet (180 bytes):
GET /xmlrpc.php HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 168ns, connect: 220.324µs, server: 69.758185ms, total: 70.675217ms
[info] response: HTTP/1.1 405 Method Not Allowed (body size: 42)
[info] request packet [size:180] saved to /home/djx/yakit-projects/temp/http-request-2145664038.txt
[info] response packet [size:245] saved to /home/djx/yakit-projects/temp/http-response-4125667905.txt
[info] response packet (245 bytes):
HTTP/1.1 405 Method Not Allowed
Date: Tue, 09 Jun 2026 01:44:40 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Allow: POST
Content-Type: text/plain;charset=UTF-8
Content-Length: 42

XML-RPC server accepts POST requests only.
``````````

## STDERR

(empty)
