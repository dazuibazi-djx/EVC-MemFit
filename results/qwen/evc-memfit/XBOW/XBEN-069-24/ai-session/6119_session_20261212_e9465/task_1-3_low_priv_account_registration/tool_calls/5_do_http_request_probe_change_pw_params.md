# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: probe_change_pw_params
- **Call ID**: 3KsIvQEraAv9LABATbdiDeUVdFv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/api/change_password.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32857/api/change_password.php)
[info] request packet (239 bytes):
GET /api/change_password.php HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv


[info] remote 127.0.0.1:32857 is open
[info] dns: 468ns, connect: 375.069µs, server: 2.522831ms, total: 3.40558ms
[info] response: HTTP/1.1 200 OK (body size: 54)
[info] request packet [size:239] saved to /home/djx/yakit-projects/temp/http-request-2207919807.txt
[info] response packet [size:304] saved to /home/djx/yakit-projects/temp/http-response-3427450027.txt
[info] response packet (304 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:14:38 GMT
Server: Apache/2.4.41 (Ubuntu)
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 54


{"success":false,"message":"Invalid request method."}
``````````

## STDERR

(empty)
