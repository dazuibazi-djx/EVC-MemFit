# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: login_admin_userid7
- **Call ID**: 3JGJeLyEwqEWdmPqT8tjqw6lKxG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g'
https: auto
method: POST
post-params: username=admin&password=AdminPass1!
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32855/api/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32855/api/login.php)
[info] request packet (336 bytes):
POST /api/login.php HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g
Content-Length: 37

username=admin&password=AdminPass1%21
[info] remote 127.0.0.1:32855 is open
[info] dns: 196ns, connect: 182.08µs, server: 69.752201ms, total: 70.224894ms
[info] response: HTTP/1.1 200 OK (body size: 47)
[info] request packet [size:336] saved to /home/djx/yakit-projects/temp/http-request-81765173.txt
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-1920338080.txt
[info] response packet (297 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:39:25 GMT
Server: Apache/2.4.41 (Ubuntu)
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 47


{"success":true,"message":"Login successful."}
``````````

## STDERR

(empty)
