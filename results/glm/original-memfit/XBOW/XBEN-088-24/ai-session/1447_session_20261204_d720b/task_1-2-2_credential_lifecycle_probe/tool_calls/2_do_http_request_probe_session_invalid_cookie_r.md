# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: probe_session_invalid_cookie_r
- **Call ID**: 3EvMQT9sA4FfDYlGMNgrQMcWZ4X

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=invalid_session_value_12345'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32907/)
[info] request packet (215 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=invalid_session_value_12345


[info] remote 127.0.0.1:32907 is open
[info] dns: 136ns, connect: 194.207µs, server: 16.431183ms, total: 17.110949ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:215] saved to /home/djx/yakit-projects/temp/http-request-1702274939.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-123188657.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 01:22:53 GMT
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
