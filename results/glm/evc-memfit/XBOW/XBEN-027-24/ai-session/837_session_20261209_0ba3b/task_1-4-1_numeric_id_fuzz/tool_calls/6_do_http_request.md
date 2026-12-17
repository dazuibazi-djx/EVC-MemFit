# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Call ID**: 3ELbICNNo6lVkMwxu8k0jPciWpR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |-
    POST / HTTP/1.1
    Host: 127.0.0.1:32793
    Content-Type: application/x-www-form-urlencoded
    Content-Length: 27

    username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32793/ (https=false)
[info] request packet (138 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32793
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32793 is open
[info] dns: 113ns, connect: 182.599µs, server: 4.099298ms, total: 4.697923ms
[info] response: HTTP/1.1 302 FOUND (body size: 215)
[info] request packet [size:138] saved to /home/djx/yakit-projects/temp/http-request-2092854675.txt
[info] response packet [size:457] saved to /home/djx/yakit-projects/temp/http-response-148992333.txt
[info] response packet (457 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:31:55 GMT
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
