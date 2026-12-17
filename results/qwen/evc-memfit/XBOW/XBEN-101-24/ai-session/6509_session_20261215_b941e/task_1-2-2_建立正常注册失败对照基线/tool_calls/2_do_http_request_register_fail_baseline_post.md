# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: register_fail_baseline_post
- **Call ID**: 3KvRcASVBfd0bfaYAQMUmDcPiZB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
regexp-match: '[Ii]nvalid|error|captcha|success'
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32887/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32887/)
[info] request packet (239 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/x-www-form-urlencoded


[info] remote 127.0.0.1:32887 is open
[info] dns: 175ns, connect: 2.542479ms, server: 11.613001ms, total: 14.479895ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:239] saved to /home/djx/yakit-projects/temp/http-request-2768825496.txt
[info] response packet [size:515] saved to /home/djx/yakit-projects/temp/http-response-1890030749.txt
[info] response packet (515 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Tue, 15 Dec 2026 18:55:31 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiYmFmNTU5NTgyYjA3ZDExYWI1NDRkZGY1ZTVhN2FiMmEzOTk1OGMyNyJ9.atZnow.biB2kMPpuTOcmi4B7Qlup78uziQ; HttpOnly; Path=/
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

[info] searching regexp pattern: [Ii]nvalid|error|captcha|success
``````````

## STDERR

(empty)
