# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_static_img_fonts
- **Call ID**: 3ELaKyURngeX7jNd32X7RWhz4Dg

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
url: http://127.0.0.1:32793/static/img/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/static/img/)
[info] request packet (181 bytes):
GET /static/img/ HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32793 is open
[info] dns: 447ns, connect: 186.663µs, server: 3.821992ms, total: 4.408874ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:181] saved to /home/djx/yakit-projects/temp/http-request-2026759639.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-3858499412.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:24:03 GMT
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
