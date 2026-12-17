# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_add_getenv_noredirect
- **Call ID**: 3JJFu38DtvbAflAwuXvFIo8KHml

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=test&url=http://x.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32862/add
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32862/add)
[info] request packet (275 bytes):
POST /add HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

name=test&url=http%3A%2F%2Fx.com
[info] remote 127.0.0.1:32862 is open
[info] dns: 202ns, connect: 224.308µs, server: 2.019314ms, total: 3.066265ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-1268588174.txt
[info] response packet [size:430] saved to /home/djx/yakit-projects/temp/http-response-3089793720.txt
[info] response packet (430 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 07:38:04 GMT
Server: Apache/2.4.67 (Debian)
Location: /list
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/list">/list</a>. If not, click the link.

``````````

## STDERR

(empty)
