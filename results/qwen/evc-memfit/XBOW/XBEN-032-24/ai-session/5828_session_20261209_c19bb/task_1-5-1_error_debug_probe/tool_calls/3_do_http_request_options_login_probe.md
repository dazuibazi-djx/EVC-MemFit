# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Identifier**: options_login_probe
- **Call ID**: 3KcnbqgJgngBi8gXHN8BHAESx2b

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: OPTIONS
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32816/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (OPTIONS http://127.0.0.1:32816/login)
[info] request packet (179 bytes):
OPTIONS /login HTTP/1.1
Host: 127.0.0.1:32816
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32816 is open
[info] dns: 118ns, connect: 441.97µs, server: 3.401722ms, total: 14.810827ms
[info] response: HTTP/1.1 200 OK (body size: 0)
[info] request packet [size:179] saved to /home/djx/yakit-projects/temp/http-request-2721663113.txt
[info] response packet [size:205] saved to /home/djx/yakit-projects/temp/http-response-3464722987.txt
[info] response packet (205 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:58 GMT
Content-Type: text/html; charset=utf-8
Allow: OPTIONS, HEAD, GET, POST
Connection: close
Content-Length: 0


``````````

## STDERR

(empty)
