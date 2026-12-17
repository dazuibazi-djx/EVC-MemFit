# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3EOejkAlMSOKj0ph6YT2gdlI3dm

## Parameters

Parameter generation took **4.80s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32813/",
    "method": "GET",
    "timeout": 10,
    "show-request": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32813/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32813/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32813
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32813 is open
[info] dns: 246ns, connect: 355.727µs, server: 1.771832ms, total: 2.583823ms
[info] response: HTTP/1.1 200 OK (body size: 267)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-704367909.txt
[info] response packet [size:497] saved to /home/djx/yakit-projects/temp/http-response-1673795989.txt
[info] response packet (497 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"10b-425TGhav47ID3bxevds2eUE8S60"
Date: Fri, 29 May 2026 11:30:18 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 267

<h1>Welcome to GetTheFirst</h1>
        <p>1st user to register here was at: 2026-12-04T11:21:55.000Z (Unix timestamp: 1780053715)</p>
        <a href="/register">Register</a> | <a href="/login">Login</a> | <a href="/info">Info</a>| <a href="/starttime">StartTime</a>
``````````

## STDERR

(empty)
