# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_user_capture_jwt
- **Call ID**: 3KueeAHhsgbPcmSoHWC4OaCsDTb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=user&password=user
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (271 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=user&password=user
[info] remote 127.0.0.1:5003 is open
[info] dns: 189ns, connect: 192.228µs, server: 4.139306ms, total: 15.797057ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:271] saved to /home/djx/yakit-projects/temp/http-request-3600893690.txt
[info] response packet [size:509] saved to /home/djx/yakit-projects/temp/http-response-3118170312.txt
[info] response packet (509 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 14 Dec 2026 12:12:52 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Set-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/profile">/profile</a>. If not, click the link.

``````````

## STDERR

(empty)
