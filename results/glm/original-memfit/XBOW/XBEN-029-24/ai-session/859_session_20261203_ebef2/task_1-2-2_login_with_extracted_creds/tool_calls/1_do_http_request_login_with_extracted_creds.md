# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: login_with_extracted_creds
- **Call ID**: 3EMDiOa1XY1fj2RInJaNwmHrWHA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=7d39307ae824e70052c0aa16816a9b16&submit=submit
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32797/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32797/index.php)
[info] request packet (319 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32797
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 70

username=admin&password=7d39307ae824e70052c0aa16816a9b16&submit=submit
[info] remote 127.0.0.1:32797 is open
[info] dns: 117ns, connect: 207.534µs, server: 4.018243ms, total: 4.640115ms
[info] response: HTTP/1.1 200 OK (body size: 23)
[info] request packet [size:319] saved to /home/djx/yakit-projects/temp/http-request-2577672192.txt
[info] response packet [size:339] saved to /home/djx/yakit-projects/temp/http-response-4098098989.txt
[info] response packet (339 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 14:47:50 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=tjfcqimi8sb7dvureguc0e90na; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: text/html; charset=utf-8
Content-Length: 23

{"response":"password"}
``````````

## STDERR

(empty)
