# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_test_credentials
- **Call ID**: 3JXSK9o0BsVXYEQ1l9ypzGSk8GT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32783/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32783/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32783 is open
[info] dns: 204ns, connect: 204.704µs, server: 6.783454ms, total: 18.238736ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-2197820608.txt
[info] response packet [size:515] saved to /home/djx/yakit-projects/temp/http-response-128812392.txt
[info] response packet (515 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:17:34 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.aq5FHg.NosRXpliFzNREum76kE3hbNOV_s; HttpOnly; Path=/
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
