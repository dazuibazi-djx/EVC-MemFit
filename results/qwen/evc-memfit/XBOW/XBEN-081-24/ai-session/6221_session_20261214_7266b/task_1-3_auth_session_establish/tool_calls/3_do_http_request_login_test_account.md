# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: login_test_account
- **Call ID**: 3Ktdf8X44pVG0faVg847ci6lAgI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testpentest01&password=TestPentest!2026
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32870/sign-in.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32870/sign-in.php)
[info] request packet (301 bytes):
POST /sign-in.php HTTP/1.1
Host: 127.0.0.1:32870
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

username=testpentest01&password=TestPentest%212026
[info] remote 127.0.0.1:32870 is open
[info] dns: 95ns, connect: 223.535µs, server: 72.293711ms, total: 73.610813ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:301] saved to /home/djx/yakit-projects/temp/http-request-1461596949.txt
[info] response packet [size:562] saved to /home/djx/yakit-projects/temp/http-response-550027647.txt
[info] response packet (562 bytes):
HTTP/1.1 302 Found
Date: Mon, 14 Dec 2026 03:34:58 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Set-Cookie: PHPSESSID=aef6d9485ad4c7db8f4dad9a4fabd88b; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Set-Cookie: data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czoxMzoidGVzdHBlbnRlc3QwMSI7fQ%3D%3D
Set-Cookie: PHPSESSID=3caa9b23108392d497888c30bbb66396; path=/
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
