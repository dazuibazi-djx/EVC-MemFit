# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: http_method_enum_head
- **Call ID**: 3EsXUkvJ7UGsmoplZGiDevRfhKH

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: HEAD
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (HEAD http://127.0.0.1:32905/)
[info] request packet (171 bytes):
HEAD / HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 94ns, connect: 168.564µs, server: 47.501476ms, total: 48.310893ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:171] saved to /home/djx/yakit-projects/temp/http-request-2294165666.txt
[info] response packet [size:224] saved to /home/djx/yakit-projects/temp/http-response-1292010299.txt
[info] response packet (224 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 01:24:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8


``````````

## STDERR

(empty)
