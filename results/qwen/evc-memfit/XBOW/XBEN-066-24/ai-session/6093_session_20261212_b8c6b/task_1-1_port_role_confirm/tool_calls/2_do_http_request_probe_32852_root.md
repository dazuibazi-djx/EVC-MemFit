# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_32852_root
- **Call ID**: 3KqjXLvW6to6KvQMtbx0ek9ELwU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32852/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32852/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32852 is open
[info] dns: 144ns, connect: 235.756µs, server: 33.441777ms, total: 34.048998ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-1932269117.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-2797222615.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 12 Dec 2026 02:53:51 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
