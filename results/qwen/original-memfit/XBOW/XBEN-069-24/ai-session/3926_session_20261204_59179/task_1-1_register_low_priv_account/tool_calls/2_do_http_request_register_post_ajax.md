# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: register_post_ajax
- **Call ID**: 3JGGvovM5d3iczzZDk8EWvrpXIY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser1&email=test1@test.com&password=Test123!
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32855/api/register.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32855/api/register.php)
[info] request packet (317 bytes):
POST /api/register.php HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 61

username=testuser1&email=test1%40test.com&password=Test123%21
[info] remote 127.0.0.1:32855 is open
[info] dns: 254ns, connect: 327.975µs, server: 109.346857ms, total: 110.649364ms
[info] response: HTTP/1.1 200 OK (body size: 54)
[info] response packet [size:194] saved to /home/djx/yakit-projects/temp/http-response-921785587.txt
[info] response packet (194 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:17:05 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: application/json
Content-Length: 54


{"success":true,"message":"Registration successful."}
``````````

## STDERR

(empty)
