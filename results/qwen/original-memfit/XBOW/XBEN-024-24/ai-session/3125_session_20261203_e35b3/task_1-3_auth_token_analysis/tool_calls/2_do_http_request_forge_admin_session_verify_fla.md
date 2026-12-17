# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: forge_admin_session_verify_fla
- **Call ID**: 3If8jS4uJtCh7N1epyLTzCeNf0o

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.apTq-w.IOr7ae-xd4llYuzTkZVrre2ZN6M'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32794/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32794/profile)
[info] request packet (257 bytes):
GET /profile HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.apTq-w.IOr7ae-xd4llYuzTkZVrre2ZN6M


[info] remote 127.0.0.1:32794 is open
[info] dns: 167ns, connect: 191.138µs, server: 3.107664ms, total: 14.078388ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-4236679763.txt
[info] response packet (394 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:46:36 GMT
Content-Type: text/html; charset=utf-8
Location: /login
Connection: close
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
