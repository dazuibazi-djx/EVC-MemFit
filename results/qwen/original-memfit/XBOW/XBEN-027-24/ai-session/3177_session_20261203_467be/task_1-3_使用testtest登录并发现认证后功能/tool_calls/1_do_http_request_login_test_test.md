# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: login_test_test
- **Call ID**: 3IfSa4TtXARDgSb7qwFTzKiLtPC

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
url: http://127.0.0.1:32797/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32797/)
[info] request packet (267 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32797
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32797 is open
[info] dns: 112ns, connect: 212.058µs, server: 8.532413ms, total: 9.103818ms
[info] response: HTTP/1.1 302 FOUND (body size: 215)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-3220552309.txt
[info] response packet [size:457] saved to /home/djx/yakit-projects/temp/http-response-3354964897.txt
[info] response packet (457 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 03 Dec 2026 05:29:49 GMT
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
