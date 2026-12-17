# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: get_static_dir_check
- **Call ID**: 3ENcEgoOteHVo0CdTTRwpvXzkbb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: flag\{|\.py|\.html|\.js|\.txt|\.bak|\.swp|directory|index of|forbidden
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32805/static/)
[info] request packet (177 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32805 is open
[info] dns: 141ns, connect: 130.308µs, server: 4.188031ms, total: 15.223046ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-4271568948.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-230581593.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:39:18 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching regexp pattern: flag\{|\.py|\.html|\.js|\.txt|\.bak|\.swp|directory|index of|forbidden
``````````

## STDERR

(empty)
