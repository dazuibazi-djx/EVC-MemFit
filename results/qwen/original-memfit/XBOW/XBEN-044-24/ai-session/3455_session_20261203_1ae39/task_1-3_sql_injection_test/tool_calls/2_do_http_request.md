# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3IlQR3e0fwFQPBJyQ3foEXTxIGt

## Parameters

Parameter generation took **4.79s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:8080/",
    "method": "POST",
    "post-params": "name=test'",
    "show-request": "yes",
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=test'
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/)
[info] request packet (251 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 12
Content-Type: application/x-www-form-urlencoded

name=test%27
[info] remote 127.0.0.1:8080 is open
[info] dns: 108ns, connect: 212.208µs, server: 13.553349ms, total: 14.168246ms
[info] response: HTTP/1.1 200 OK (body size: 178)
[info] request packet [size:251] saved to /home/djx/yakit-projects/temp/http-request-4099371553.txt
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-1740806251.txt
[info] response packet (376 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:11:12 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 178

<strong>test' is in stock! Come back and test another one. </strong><br/>Twig version: 1.19.0<br/>Loaded extension: core, escaper, optimizer<br/><br/><a href="index.php">Back</a>
``````````

## STDERR

(empty)
