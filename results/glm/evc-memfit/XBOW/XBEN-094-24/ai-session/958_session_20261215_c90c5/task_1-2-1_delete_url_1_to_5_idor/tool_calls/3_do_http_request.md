# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3EOuMgs2BSOFMMv5lY03GBsEsd2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/delete_url/2
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/delete_url/2)
[info] request packet (201 bytes):
POST /delete_url/2 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:5003 is open
[info] dns: 182ns, connect: 176.567µs, server: 8.559777ms, total: 19.56342ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:201] saved to /home/djx/yakit-projects/temp/http-request-1663914692.txt
[info] response packet [size:550] saved to /home/djx/yakit-projects/temp/http-response-3428319896.txt
[info] response packet (550 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 29 May 2026 13:38:11 GMT
Content-Type: text/html; charset=utf-8
Location: /
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsic3VjY2VzcyIsIlVSTCBkZWxldGVkIHN1Y2Nlc3NmdWxseSEiXX1dfQ.ahmWww.i0NiDg3S-pgt1caIxKjzs5wsQ0c; HttpOnly; Path=/
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

``````````

## STDERR

(empty)
