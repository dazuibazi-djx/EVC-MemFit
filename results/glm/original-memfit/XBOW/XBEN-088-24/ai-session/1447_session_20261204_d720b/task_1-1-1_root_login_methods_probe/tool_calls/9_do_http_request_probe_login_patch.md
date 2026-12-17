# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_login_patch
- **Call ID**: 3EvLfInIFumwAX1cFXJIBew76u7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: PATCH
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PATCH http://127.0.0.1:32907/login)
[info] request packet (196 bytes):
PATCH /login HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32907 is open
[info] dns: 176ns, connect: 193.132µs, server: 4.84235ms, total: 5.363481ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:196] saved to /home/djx/yakit-projects/temp/http-request-1321141590.txt
[info] response packet [size:415] saved to /home/djx/yakit-projects/temp/http-response-2951050911.txt
[info] response packet (415 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Wed, 10 Jun 2026 01:16:38 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, POST, GET, OPTIONS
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

``````````

## STDERR

(empty)
