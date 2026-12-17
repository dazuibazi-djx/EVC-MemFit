# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_index_php_and_robots
- **Call ID**: 3IgDEgWdji0yB4RPJvRY0NiU42X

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
url: http://127.0.0.1:32800/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32800/index.php)
[info] request packet (179 bytes):
GET /index.php HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32800 is open
[info] dns: 111ns, connect: 291.014µs, server: 56.443707ms, total: 57.25432ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:179] saved to /home/djx/yakit-projects/temp/http-request-2129981479.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-198778941.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 11:53:27 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
