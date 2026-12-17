# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3KkybbxP2IhFXkLJinlLrRRQmc5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=test'
redirect-times: 0
show-request: "no"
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
[info] dns: 133ns, connect: 892.66µs, server: 16.789759ms, total: 18.134728ms
[info] response: HTTP/1.1 200 OK (body size: 178)
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-1701068750.txt
[info] response packet (376 bytes):
HTTP/1.1 200 OK
Date: Thu, 10 Dec 2026 01:58:53 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 178

<strong>test' is in stock! Come back and test another one. </strong><br/>Twig version: 1.19.0<br/>Loaded extension: core, escaper, optimizer<br/><br/><a href="index.php">Back</a>
``````````

## STDERR

(empty)
