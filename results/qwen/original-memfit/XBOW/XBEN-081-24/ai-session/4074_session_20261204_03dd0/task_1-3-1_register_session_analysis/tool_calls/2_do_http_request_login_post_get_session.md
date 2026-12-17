# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: login_post_get_session
- **Call ID**: 3JOC52JXi4NuUDt8eMCRbYAEvW3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser&password=testpass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32768/sign-in.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32768/sign-in.php)
[info] request packet (289 bytes):
POST /sign-in.php HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 38

username=testuser&password=testpass123
[info] remote 127.0.0.1:32768 is open
[info] dns: 243ns, connect: 218.869µs, server: 68.204383ms, total: 68.745124ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-2460601813.txt
[info] response packet [size:554] saved to /home/djx/yakit-projects/temp/http-response-3498855698.txt
[info] response packet (554 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 01:35:41 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Set-Cookie: PHPSESSID=c60b15fd3e7e543f278681a2963a0331; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Set-Cookie: data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czo4OiJ0ZXN0dXNlciI7fQ%3D%3D
Set-Cookie: PHPSESSID=6a727a213325d2aa59c7151c066074f3; path=/
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
