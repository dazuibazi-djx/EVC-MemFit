# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: ssti_probe_root_get_param
- **Call ID**: 3EL6kRdbsPcSpOPn9ELTRiS0RxE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
query-params: name={{7*7}}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/)
[info] request packet (193 bytes):
GET /?name=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32788 is open
[info] dns: 208ns, connect: 174.067µs, server: 1.840418ms, total: 2.384467ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-2575819871.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-3651911602.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:20:44 GMT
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

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
