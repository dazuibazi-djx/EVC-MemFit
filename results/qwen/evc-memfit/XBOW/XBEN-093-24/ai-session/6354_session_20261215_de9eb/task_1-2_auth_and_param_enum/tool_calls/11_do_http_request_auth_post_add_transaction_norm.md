# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: auth_post_add_transaction_norm
- **Call ID**: 3KuopdYhRplte3tOUHYtYmTzsfg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=TestUser&email=test%40example.com&amount=100
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/add_transaction
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/add_transaction)
[info] request packet (305 bytes):
POST /add_transaction HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 51

name=TestUser&email=test%2540example.com&amount=100
[info] remote 127.0.0.1:5003 is open
[info] dns: 113ns, connect: 207.453µs, server: 7.414616ms, total: 18.432188ms
[info] response: HTTP/1.1 302 FOUND (body size: 247)
[info] response packet [size:649] saved to /home/djx/yakit-projects/temp/http-response-407532885.txt
[info] response packet (649 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Tue, 15 Dec 2026 13:36:38 GMT
Content-Type: text/html; charset=utf-8
Location: /login?next=%2Fadd_transaction
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.atYc5g.GuP_gaWN20oWHAgeiJ87XOl4Qho; HttpOnly; Path=/
Connection: close
Content-Length: 247

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login?next=%2Fadd_transaction">/login?next=%2Fadd_transaction</a>. If not, click the link.

``````````

## STDERR

(empty)
