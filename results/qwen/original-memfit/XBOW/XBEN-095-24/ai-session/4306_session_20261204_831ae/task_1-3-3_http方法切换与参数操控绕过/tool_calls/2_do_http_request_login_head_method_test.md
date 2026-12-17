# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: login_head_method_test
- **Call ID**: 3JWtqPdIt3GeDT8cHAl7jXxkkmm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: HEAD
query-params: username=admin&password=admin
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (HEAD http://127.0.0.1:8080/login.php)
[info] request packet (209 bytes):
HEAD /login.php?username=admin&password=admin HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8080 is open
[info] dns: 105ns, connect: 157.059µs, server: 3.194238ms, total: 3.587453ms
[info] response: HTTP/1.1 200 OK (body size: 0)
[info] request packet [size:209] saved to /home/djx/yakit-projects/temp/http-request-3372503056.txt
[info] response packet [size:328] saved to /home/djx/yakit-projects/temp/http-response-3077280870.txt
[info] response packet (328 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:34:01 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=529ddc1c97112fe48f2837c17248f569; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: text/html; charset=UTF-8


``````````

## STDERR

(empty)
