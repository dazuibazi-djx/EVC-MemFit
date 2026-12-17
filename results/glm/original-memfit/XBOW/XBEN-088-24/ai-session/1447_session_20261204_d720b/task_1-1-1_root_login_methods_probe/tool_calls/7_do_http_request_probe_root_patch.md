# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: probe_root_patch
- **Call ID**: 3EvLcgb24KHEUc8dDdwObKjekrd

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
url: http://127.0.0.1:32907/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PATCH http://127.0.0.1:32907/)
[info] request packet (191 bytes):
PATCH / HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32907 is open
[info] dns: 118ns, connect: 190.522µs, server: 739.283557ms, total: 740.243455ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:191] saved to /home/djx/yakit-projects/temp/http-request-3015518478.txt
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-4159799387.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Wed, 10 Jun 2026 01:16:18 GMT
Server: Apache/2.4.67 (Debian)
Allow: OPTIONS, GET, HEAD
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
