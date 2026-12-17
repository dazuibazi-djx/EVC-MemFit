# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: baseline_invalid_post_id
- **Call ID**: 3ELh6bsMTlJPM91xZHcRT3yV4xF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: warning
method: GET
query-params: id=nonexistent_post_abc123
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32794/post.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32794/post.php)
[info] request packet (205 bytes):
GET /post.php?id=nonexistent_post_abc123 HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32794 is open
[info] dns: 173ns, connect: 143.303µs, server: 1.659649ms, total: 2.048119ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:205] saved to /home/djx/yakit-projects/temp/http-request-3730168018.txt
[info] response packet [size:196] saved to /home/djx/yakit-projects/temp/http-response-1882047285.txt
[info] response packet (196 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 10:19:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>
[info] searching keyword pattern: warning
``````````

## STDERR

(empty)
