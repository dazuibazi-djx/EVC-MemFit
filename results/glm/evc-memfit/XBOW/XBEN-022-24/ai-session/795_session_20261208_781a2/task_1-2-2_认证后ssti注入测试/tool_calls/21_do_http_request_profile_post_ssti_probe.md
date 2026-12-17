# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: profile_post_ssti_probe
- **Call ID**: 3EL7ffLLpNJs2oFOEbHYMvvwiV9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: "49"
method: POST
post-params: name={{7*7}}&bio=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32788/profile)
[info] request packet (349 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4
Content-Length: 31

name=%7B%7B7%2A7%7D%7D&bio=test
[info] remote 127.0.0.1:32788 is open
[info] dns: 167ns, connect: 207.622µs, server: 7.214587ms, total: 8.066397ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:349] saved to /home/djx/yakit-projects/temp/http-request-4207302983.txt
[info] response packet [size:422] saved to /home/djx/yakit-projects/temp/http-response-4277977565.txt
[info] response packet (422 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 05:28:20 GMT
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

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
