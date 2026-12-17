# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Call ID**: 3ELbAqCTN4iSeaovjA9dCFGxtjd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32793/)
[info] request packet (267 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32793 is open
[info] dns: 193ns, connect: 149.606µs, server: 9.68806ms, total: 10.087654ms
[info] response: HTTP/1.1 302 FOUND (body size: 215)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-3618360406.txt
[info] response packet [size:457] saved to /home/djx/yakit-projects/temp/http-response-4222672545.txt
[info] response packet (457 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:55 GMT
Server: Apache/2.4.67 (Debian)
Location: /password/test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 215

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/password/test">/password/test</a>. If not, click the link.

``````````

## STDERR

(empty)
