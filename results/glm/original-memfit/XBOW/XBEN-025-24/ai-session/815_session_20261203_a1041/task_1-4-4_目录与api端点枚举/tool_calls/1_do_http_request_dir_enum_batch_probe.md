# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-4
- **Identifier**: dir_enum_batch_probe
- **Call ID**: 3ELLCLJPXAU3qdfGD62oy8se4gW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=Yyx6BVOOrFU9IulPEIrwz0qsyj1OHCiP'
https: auto
keyword: flag
method: GET
redirect-times: 0
regexp-match: 200 OK|403 Forbidden|401 Unauthorized|flag\{|admin|api|swagger|debug|traceback
show-request: "no"
timeout: 15
url: http://127.0.0.1:32790/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/)
[info] request packet (222 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=Yyx6BVOOrFU9IulPEIrwz0qsyj1OHCiP


[info] remote 127.0.0.1:32790 is open
[info] dns: 122ns, connect: 151.609µs, server: 5.683217ms, total: 6.551685ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-154117945.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: flag
[info] searching regexp pattern: 200 OK|403 Forbidden|401 Unauthorized|flag\{|admin|api|swagger|debug|traceback
[info] regexp match:
   1 > HTTP/1.1 200 OK
                 ^~~~~~
   2 | Date: Thu, 28 May 2026 07:19:34 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8

``````````

## STDERR

(empty)
