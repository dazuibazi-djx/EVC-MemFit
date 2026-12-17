# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_login_valid_creds
- **Call ID**: 3JXUCSE6uAhKufGcaSoSrlk1d1i

## Parameters

Parameter generation took **1.31s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"do_http_request","identifier":"post_login_valid_creds","params":{"url":"http://127.0.0.1:32784/login","method":"POST","post-params":"username=test1&password=test1","redirect-times":0,"show-request":"yes","timeout":10,"content-type":"application/x-www-form-urlencoded"}}
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test1&password=test1
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32784/login)
[info] request packet (274 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=test1&password=test1
[info] remote 127.0.0.1:32784 is open
[info] dns: 155ns, connect: 187.207µs, server: 21.317607ms, total: 32.687053ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-2426961181.txt
[info] response packet [size:494] saved to /home/djx/yakit-projects/temp/http-response-1416812795.txt
[info] response packet (494 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:33:23 GMT
Content-Type: text/html; charset=utf-8
Location: /welcome
Set-Cookie: session=eb51e98811b54b15da8f0acc0ce6b88f8353fcd2b13abe9339cc135ff101d97e; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/welcome">/welcome</a>. If not, click the link.

``````````

## STDERR

(empty)
