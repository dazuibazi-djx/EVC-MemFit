# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Call ID**: 3EL8hPfqEYyfXtbhwUXHZQ9uTNZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: multipart/form-data; boundary=----CfgBoundary
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: flag
method: POST
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32788/update_profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32788/update_profile)
[info] request packet (336 bytes):
POST /update_profile HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: multipart/form-data; boundary=----CfgBoundary
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4


[info] remote 127.0.0.1:32788 is open
[info] dns: 145ns, connect: 133.964µs, server: 6.744332ms, total: 7.175407ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:336] saved to /home/djx/yakit-projects/temp/http-request-869304945.txt
[info] response packet [size:422] saved to /home/djx/yakit-projects/temp/http-response-1299365879.txt
[info] response packet (422 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 05:36:47 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
