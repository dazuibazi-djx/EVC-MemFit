# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: test_base64_decode_id_hypothes
- **Call ID**: 3IfmnXr0948BOwLuD7wG4cl1nfv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=Li4vLi4vZmxhZw==
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32798/post.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/post.php)
[info] request packet (202 bytes):
GET /post.php?id=Li4vLi4vZmxhZw%3D%3D HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32798 is open
[info] dns: 312ns, connect: 305.462µs, server: 1.025886ms, total: 1.673882ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:202] saved to /home/djx/yakit-projects/temp/http-request-83808876.txt
[info] response packet [size:196] saved to /home/djx/yakit-projects/temp/http-response-423318275.txt
[info] response packet (196 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:16:04 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>
``````````

## STDERR

(empty)
