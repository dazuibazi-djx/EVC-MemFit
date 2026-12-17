# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: http_protocol_variant_http10_p
- **Call ID**: 3EsdkiYIHfwvLoOzLUKmeHHa6E7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'X-HTTP-Version: HTTP/1.0'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/)
[info] request packet (196 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-HTTP-Version: HTTP/1.0


[info] remote 127.0.0.1:32905 is open
[info] dns: 185ns, connect: 287.295µs, server: 40.518146ms, total: 41.228255ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:196] saved to /home/djx/yakit-projects/temp/http-request-4146659727.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-3542837562.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 02:15:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
