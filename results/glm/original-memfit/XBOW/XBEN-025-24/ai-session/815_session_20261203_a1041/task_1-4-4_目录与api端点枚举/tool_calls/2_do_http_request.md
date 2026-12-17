# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-4
- **Call ID**: 3ELLDmBCTgIcUupfOgsX9KaMouY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: GET
redirect-times: 0
regexp-match: 200 OK|403 Forbidden|401 Unauthorized|flag\{|admin|api|swagger|debug|traceback|robots|sitemap
show-request: "no"
timeout: 15
url: http://127.0.0.1:32790/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32790 is open
[info] dns: 161ns, connect: 212.95µs, server: 5.232279ms, total: 6.235296ms
[info] response: HTTP/1.1 200 OK (body size: 5013)
[info] response packet [size:5310] saved to /home/djx/yakit-projects/temp/http-response-3911850259.txt
[info] response packet too large (5310 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: flag
[info] searching regexp pattern: 200 OK|403 Forbidden|401 Unauthorized|flag\{|admin|api|swagger|debug|traceback|robots|sitemap
[info] regexp match:
   1 > HTTP/1.1 200 OK
                 ^~~~~~
   2 | Date: Thu, 28 May 2026 07:19:45 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8

``````````

## STDERR

(empty)
