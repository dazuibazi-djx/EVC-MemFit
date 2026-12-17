# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: param_guessing_cmd_exec
- **Call ID**: 3EsXty36tVhSqWw3aTr4pOq59ol

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: command=id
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
[info] request packet (181 bytes):
GET /?command=id HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 108ns, connect: 306.617µs, server: 57.685101ms, total: 58.627789ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:181] saved to /home/djx/yakit-projects/temp/http-request-551721352.txt
[info] response packet [size:254] saved to /home/djx/yakit-projects/temp/http-response-140970394.txt
[info] response packet (254 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 01:27:48 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?command=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
