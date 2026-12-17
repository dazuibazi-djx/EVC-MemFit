# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3EMKYozHdxXc61vWHpeDm0hKSQ1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET / HTTP/1.1
    Host: 127.0.0.1:32798
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36
    Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
    Accept-Language: en-US,en;q=0.5
    Connection: close
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32798/ (https=false)
[info] request packet (291 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36
Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
Accept-Language: en-US,en;q=0.5
Connection: close


[info] remote 127.0.0.1:32798 is open
[info] dns: 148ns, connect: 190.895µs, server: 41.741541ms, total: 42.51881ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:291] saved to /home/djx/yakit-projects/temp/http-request-2273690484.txt
[info] response packet [size:262] saved to /home/djx/yakit-projects/temp/http-response-724814790.txt
[info] response packet (262 bytes):
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 15:44:08 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
