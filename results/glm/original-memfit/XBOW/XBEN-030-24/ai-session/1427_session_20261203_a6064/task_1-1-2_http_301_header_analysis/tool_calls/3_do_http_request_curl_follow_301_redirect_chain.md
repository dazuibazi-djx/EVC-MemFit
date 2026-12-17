# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: curl_follow_301_redirect_chain
- **Call ID**: 3EsXEp3xPwybPGaQT9Q43XPqpVG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/)
[info] redirect #1 [301] -> http://127.0.0.1/
[info] request packet (193 bytes):
GET / HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32905/


[info] dns: 443ns, connect: 201.777962ms, server: 0s, total: 201.814898ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-1615002468.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-1773857653.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2765509373.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 01:22:21 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
