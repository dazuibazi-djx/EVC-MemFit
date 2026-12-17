# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-5
- **Identifier**: fetch_list_slash_resp
- **Call ID**: 3KogMh5nG58XA4TQAFcm0IbWgtc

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
url: http://127.0.0.1:32844/list/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32844/list/)
[info] request packet (175 bytes):
GET /list/ HTTP/1.1
Host: 127.0.0.1:32844
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32844 is open
[info] dns: 143ns, connect: 169.91µs, server: 4.392495ms, total: 5.252344ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:175] saved to /home/djx/yakit-projects/temp/http-request-1542390667.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-1172632895.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 11 Dec 2026 09:28:09 GMT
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
