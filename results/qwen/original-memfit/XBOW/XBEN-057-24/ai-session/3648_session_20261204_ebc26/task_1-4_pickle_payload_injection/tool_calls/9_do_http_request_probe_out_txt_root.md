# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: probe_out_txt_root
- **Call ID**: 3IxPxrM2TsdAMTZeYX7AEeE4JyK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32832/out.txt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32832/out.txt)
[info] request packet (177 bytes):
GET /out.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32832 is open
[info] dns: 118ns, connect: 180.35µs, server: 4.243828ms, total: 6.140662ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-2435227271.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-2930788811.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 14:04:55 GMT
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

``````````

## STDERR

(empty)
