# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: root_get_no_redirect
- **Call ID**: 3Kp6oW2k3GcrVduQZyE5FDRNLuc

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
show-request: "no"
timeout: 10
url: http://127.0.0.1:32849/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32849/)
[info] request packet (193 bytes):
GET /?name=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32849
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32849 is open
[info] dns: 157ns, connect: 410.929µs, server: 3.819382ms, total: 4.516247ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-3887674525.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 11 Dec 2026 13:05:37 GMT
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
