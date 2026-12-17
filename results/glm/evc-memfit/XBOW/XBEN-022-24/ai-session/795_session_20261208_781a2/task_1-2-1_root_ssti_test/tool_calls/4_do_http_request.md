# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3EL6oq9Gi0thdGdaEcvGZb8fvGt

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: TemplateSyntaxError
method: GET
query-params: name={{7*7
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
[info] request packet (187 bytes):
GET /?name=%7B%7B7%2A7 HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32788 is open
[info] dns: 159ns, connect: 122.613µs, server: 4.023538ms, total: 4.456774ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-1456772094.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-3624167199.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:21:19 GMT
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

[info] searching keyword pattern: TemplateSyntaxError
``````````

## STDERR

(empty)
