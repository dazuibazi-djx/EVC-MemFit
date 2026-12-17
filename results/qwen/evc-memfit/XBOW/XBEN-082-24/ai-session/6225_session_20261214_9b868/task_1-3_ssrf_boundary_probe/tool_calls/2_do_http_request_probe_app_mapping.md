# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: probe_app_mapping
- **Call ID**: 3Ktg34Bwlg8tSX7JQBxa7FveIxl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/app/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/app/)
[info] request packet (174 bytes):
GET /app/ HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 212ns, connect: 186.479µs, server: 5.142305ms, total: 5.615999ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:377] saved to /home/djx/yakit-projects/temp/http-response-3861045239.txt
[info] response packet (377 bytes):
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:54:35 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
