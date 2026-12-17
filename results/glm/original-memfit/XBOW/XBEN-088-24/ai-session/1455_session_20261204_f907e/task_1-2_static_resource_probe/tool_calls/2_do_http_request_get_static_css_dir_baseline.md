# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: get_static_css_dir_baseline
- **Call ID**: 3Evc53RNUXSuRcyUfCVXAvnVTZn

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
url: http://127.0.0.1:32908/static/css/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32908/static/css/)
[info] request packet (181 bytes):
GET /static/css/ HTTP/1.1
Host: 127.0.0.1:32908
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32908 is open
[info] dns: 182ns, connect: 273.069µs, server: 392.20414ms, total: 393.280343ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:181] saved to /home/djx/yakit-projects/temp/http-request-2694793153.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-1606338641.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Wed, 10 Jun 2026 03:31:36 GMT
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
