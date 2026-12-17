# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: batch_probe_source_leak_extend
- **Call ID**: 3ELAkG5teuakPOOYKfyvs96ntSk

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: flag
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/.env
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/.env)
[info] request packet (245 bytes):
GET /.env HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4


[info] remote 127.0.0.1:32788 is open
[info] dns: 161ns, connect: 372.568µs, server: 2.095435ms, total: 2.738122ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-1361873078.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-2637723654.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 05:53:36 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
