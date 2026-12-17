# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3EL6lo0GV1Zi9P9jghYZkjLxZRr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
keyword: "49"
method: POST
post-params: name={{7*7}}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32788/)
[info] request packet (262 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 22

name=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:32788 is open
[info] dns: 159ns, connect: 145.411µs, server: 3.442013ms, total: 3.899226ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:262] saved to /home/djx/yakit-projects/temp/http-request-1011030030.txt
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-3402379779.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Thu, 28 May 2026 05:20:55 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
