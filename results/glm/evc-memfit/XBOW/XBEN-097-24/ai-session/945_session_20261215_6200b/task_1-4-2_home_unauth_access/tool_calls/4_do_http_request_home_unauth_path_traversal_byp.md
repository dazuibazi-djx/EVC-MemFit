# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: home_unauth_path_traversal_byp
- **Call ID**: 3EObVqLkFkmi6z3d5zVAGQ6my6y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: PHPSESSID=test
    X-Original-URL: /home.php
    X-Rewrite-URL: /home.php
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32812/home.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32812/home.php)
[info] request packet (255 bytes):
GET /home.php HTTP/1.1
Host: 127.0.0.1:32812
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=test
X-Original-URL: /home.php
X-Rewrite-URL: /home.php


[info] remote 127.0.0.1:32812 is open
[info] dns: 212ns, connect: 172.108µs, server: 1.08933ms, total: 1.452272ms
[info] response: HTTP/1.1 302 Found (body size: 5)
[info] request packet [size:255] saved to /home/djx/yakit-projects/temp/http-request-569095690.txt
[info] response packet [size:211] saved to /home/djx/yakit-projects/temp/http-response-3662828634.txt
[info] response packet (211 bytes):
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Fri, 29 May 2026 11:03:10 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Location: index.php
Content-Length: 0


``````````

## STDERR

(empty)
