# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: fuzz_user_id_batch
- **Call ID**: 3ELQXrNjz5ZzVQWGOoKy3N6uFYK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: POST
post-params: username=test&user_id={{payload}}&password=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32791/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32791/password/test)
[info] request packet (308 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 55

username=test&user_id=%7B%7Bpayload%7D%7D&password=test
[info] remote 127.0.0.1:32791 is open
[info] dns: 261ns, connect: 224.423µs, server: 6.504785ms, total: 7.648886ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] response packet [size:749] saved to /home/djx/yakit-projects/temp/http-response-336536138.txt
[info] response packet (749 bytes):
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 08:03:32 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; Path=/
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf21A.WbuOz-pOslE26CT88YUejBFHSxQ; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
