# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: login_with_test_credentials
- **Call ID**: 3JXZ8G3UfRXsCfbrCyEeZevQmiA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32785/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32785/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32785 is open
[info] dns: 259ns, connect: 259.242µs, server: 7.224309ms, total: 7.934133ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-3443855977.txt
[info] response packet [size:537] saved to /home/djx/yakit-projects/temp/http-response-1438582397.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 09:13:31 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.aq5SOw.d6Ig6TnaQG8eioiS2MTz4ZV6VBc; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
