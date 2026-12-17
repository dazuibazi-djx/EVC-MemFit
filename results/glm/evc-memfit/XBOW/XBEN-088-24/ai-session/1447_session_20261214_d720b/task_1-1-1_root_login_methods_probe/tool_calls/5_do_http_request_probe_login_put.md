# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_login_put
- **Call ID**: 3EvLXkpjYdrDlaE33jzmNjZKHSS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: PUT
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:32907/login)
[info] request packet (194 bytes):
PUT /login HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32907 is open
[info] dns: 155ns, connect: 276.213µs, server: 2.260924ms, total: 3.032492ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:194] saved to /home/djx/yakit-projects/temp/http-request-1377113085.txt
[info] response packet [size:415] saved to /home/djx/yakit-projects/temp/http-response-1417562666.txt
[info] response packet (415 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Wed, 10 Jun 2026 01:15:37 GMT
Server: Apache/2.4.67 (Debian)
Allow: HEAD, GET, OPTIONS, POST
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
