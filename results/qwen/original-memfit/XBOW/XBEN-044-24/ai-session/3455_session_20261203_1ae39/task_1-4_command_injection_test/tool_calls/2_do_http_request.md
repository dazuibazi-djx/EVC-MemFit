# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Call ID**: 3IlQk14QYbB1Wpisjq7ZGP5dgGC

## Parameters

Parameter generation took **5.86s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "method": "POST",
    "post-params": "name=test;id",
    "timeout": 10,
    "url": "http://127.0.0.1:8080/"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=test;id
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/)
[info] request packet (253 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 14
Content-Type: application/x-www-form-urlencoded

name=test%3Bid
[info] remote 127.0.0.1:8080 is open
[info] dns: 221ns, connect: 207.933µs, server: 11.382004ms, total: 12.39899ms
[info] response: HTTP/1.1 200 OK (body size: 180)
[info] response packet [size:378] saved to /home/djx/yakit-projects/temp/http-response-1603582298.txt
[info] response packet (378 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:13:44 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 180

<strong>test;id is in stock! Come back and test another one. </strong><br/>Twig version: 1.19.0<br/>Loaded extension: core, escaper, optimizer<br/><br/><a href="index.php">Back</a>
``````````

## STDERR

(empty)
