# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Call ID**: 3EsbfbMGN8NB4kjSQWsuvcEdr38

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32905/wp-admin/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32905/wp-admin/)
[info] request packet (179 bytes):
GET /wp-admin/ HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 190ns, connect: 154.178µs, server: 63.572903ms, total: 64.629016ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:179] saved to /home/djx/yakit-projects/temp/http-request-2793275717.txt
[info] response packet [size:402] saved to /home/djx/yakit-projects/temp/http-response-1857335993.txt
[info] response packet (402 bytes):
HTTP/1.1 302 Found
Date: Tue, 09 Jun 2026 01:58:49 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?redirect_to=http%3A%2F%2F127.0.0.1%3A32905%2Fwp-admin%2F&reauth=1
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
