# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: root_post_no_redirect
- **Call ID**: 3Kp6t4m6kFmZAWwMSG6gGIdEpiy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: POST
post-params: name={{7*7}}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32849/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32849/)
[info] request packet (262 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32849
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 22
Content-Type: application/x-www-form-urlencoded

name=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:32849 is open
[info] dns: 129ns, connect: 265.913µs, server: 4.552954ms, total: 5.249171ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-2071349416.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Fri, 11 Dec 2026 13:06:13 GMT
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
