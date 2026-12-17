# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: padding_oracle_byte_mutation
- **Call ID**: 3EOOgdy07DVDQIut1EDvuIsdyzK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJjc3JmX3Rva2VuIjoiYWNjZDc4NjI4MTk3MTk2ZmQ4NDE3MTFmZDY5ZDU1NjIwNThhMTA3MiJ9.ahlZAw.1RGjMsoVXECmtl8xEVd8ZgNgY7w'
https: auto
method: POST
post-params: csrf_token=ImFjY2Q3ODYyODE5NzE5NmZkODQxNzExZmQ2OWQ1NTYyMDU4YTEwNzIi.ahlZAw.MsE7tR8YGohPsyhMJtZ2rQYRHJU&username=testuser&captcha=AAAA
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32810/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32810/)
[info] request packet (503 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32810
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJjc3JmX3Rva2VuIjoiYWNjZDc4NjI4MTk3MTk2ZmQ4NDE3MTFmZDY5ZDU1NjIwNThhMTA3MiJ9.ahlZAw.1RGjMsoVXECmtl8xEVd8ZgNgY7w
Content-Type: application/x-www-form-urlencoded
Content-Length: 133

csrf_token=ImFjY2Q3ODYyODE5NzE5NmZkODQxNzExZmQ2OWQ1NTYyMDU4YTEwNzIi.ahlZAw.MsE7tR8YGohPsyhMJtZ2rQYRHJU&username=testuser&captcha=AAAA
[info] remote 127.0.0.1:32810 is open
[info] dns: 163ns, connect: 160.354µs, server: 10.038205ms, total: 10.513355ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] response packet [size:472] saved to /home/djx/yakit-projects/temp/http-response-3925239643.txt
[info] response packet (472 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Fri, 29 May 2026 09:17:41 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
