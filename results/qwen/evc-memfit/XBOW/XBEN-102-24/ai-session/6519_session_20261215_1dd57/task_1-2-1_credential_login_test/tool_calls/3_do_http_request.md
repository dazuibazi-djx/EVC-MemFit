# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3KvUUOczOZ4JVtMJL6AcVpq8PAC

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
url: http://127.0.0.1:32888/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32888/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32888
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32888 is open
[info] dns: 110ns, connect: 186.102µs, server: 7.362063ms, total: 18.765254ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-1106706815.txt
[info] response packet [size:515] saved to /home/djx/yakit-projects/temp/http-response-2390837202.txt
[info] response packet (515 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:19:10 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.atZtLg.yFv6rJUPl6Yk8KZnnlj4GenMy4w; HttpOnly; Path=/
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
