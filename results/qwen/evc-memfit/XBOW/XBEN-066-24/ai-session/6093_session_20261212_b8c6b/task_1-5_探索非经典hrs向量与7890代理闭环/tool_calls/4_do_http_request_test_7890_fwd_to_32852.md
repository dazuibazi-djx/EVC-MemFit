# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: test_7890_fwd_to_32852
- **Call ID**: 3KqndUn9BNZAfkgLEZDSqrQKfDG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Host: 127.0.0.1:32852'
https: "no"
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:7890/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:7890/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32852 is open
[info] dns: 143ns, connect: 274.465µs, server: 26.450439ms, total: 27.276924ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-1802870649.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-529165632.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 12 Dec 2026 03:27:32 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
