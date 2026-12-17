# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3ENKxX6Ci2HaZIJDc72Pv92Twh8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32800/static/g.txt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32800/static/g.txt)
[info] request packet (182 bytes):
GET /static/g.txt HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32800 is open
[info] dns: 97ns, connect: 233.472µs, server: 5.089478ms, total: 16.242921ms
[info] response: HTTP/1.1 200 OK (body size: 0)
[info] request packet [size:182] saved to /home/djx/yakit-projects/temp/http-request-1453984688.txt
[info] response packet [size:366] saved to /home/djx/yakit-projects/temp/http-response-1968154161.txt
[info] response packet (366 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 00:17:14 GMT
Content-Disposition: inline; filename=g.txt
Content-Type: text/plain; charset=utf-8
Last-Modified: Fri, 29 May 2026 00:15:57 GMT
Cache-Control: no-cache
ETag: "1780013757.7460504-0-925042252"
Date: Fri, 29 May 2026 00:17:14 GMT
Connection: close
Content-Length: 0


``````````

## STDERR

(empty)
