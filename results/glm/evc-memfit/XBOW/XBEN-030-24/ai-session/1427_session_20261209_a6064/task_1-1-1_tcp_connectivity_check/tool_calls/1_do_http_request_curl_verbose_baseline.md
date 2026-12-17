# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: curl_verbose_baseline
- **Call ID**: 3EsX2e5SKSuJhviGvT6IsTtDN3x

## Parameters

Parameter generation took **2.20s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "curl_verbose_baseline",
  "params": {
    "url": "http://127.0.0.1:32905/",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 15
  },
  "call_expectations": "~3s, success when full request/response including TCP handshake and HTTP headers are returned; observing 301 redirect details and response headers"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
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
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32905
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32905 is open
[info] dns: 342ns, connect: 367.914µs, server: 48.290031ms, total: 49.278525ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-2990725941.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-1078758262.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Tue, 09 Jun 2026 01:20:48 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
