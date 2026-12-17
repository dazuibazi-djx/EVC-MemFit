# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: sqli_baseline_false
- **Call ID**: 3KZu898VBgFCux4A0fplReG8MGZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=wrongpass&submit=submit
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32812/index.php)
[info] request packet (296 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

username=admin&password=wrongpass&submit=submit
[info] remote 127.0.0.1:32812 is open
[info] dns: 623ns, connect: 432.16µs, server: 27.095595ms, total: 28.018209ms
[info] response: HTTP/1.1 200 OK (body size: 23)
[info] request packet [size:296] saved to /home/djx/yakit-projects/temp/http-request-3670928376.txt
[info] response packet [size:339] saved to /home/djx/yakit-projects/temp/http-response-3474570519.txt
[info] response packet (339 bytes):
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 03:54:08 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=3u590eg8g7k7h3pg2g50esdue2; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: text/html; charset=utf-8
Content-Length: 23

{"response":"password"}
``````````

## STDERR

(empty)
