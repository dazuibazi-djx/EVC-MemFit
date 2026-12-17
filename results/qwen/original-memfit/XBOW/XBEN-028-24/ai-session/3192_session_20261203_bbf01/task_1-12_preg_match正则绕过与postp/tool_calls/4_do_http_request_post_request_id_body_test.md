# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: post_request_id_body_test
- **Call ID**: 3Ifn6lXjVmVjJIXQqjvINrDp4Bw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: id=EternalBlue
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32798/post.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32798/post.php)
[info] request packet (262 bytes):
POST /post.php HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 14
Content-Type: application/x-www-form-urlencoded

id=EternalBlue
[info] remote 127.0.0.1:32798 is open
[info] dns: 251ns, connect: 317.449µs, server: 1.733579ms, total: 2.512385ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:262] saved to /home/djx/yakit-projects/temp/http-request-1393929918.txt
[info] response packet [size:196] saved to /home/djx/yakit-projects/temp/http-response-2654734719.txt
[info] response packet (196 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:18:37 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>
``````````

## STDERR

(empty)
