# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: baseline_false_normal
- **Call ID**: 3Ig24dmqZCf9diaiV5EEXvK3W8B

## Parameters

Parameter generation took **9.55s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "baseline_false_normal",
  "params": {
    "url": "http://127.0.0.1:32799/index.php",
    "method": "POST",
    "post-params": "username=admin&password=wrongpass123&submit=submit",
    "content-type": "application/x-www-form-urlencoded",
    "https": "auto",
    "timeout": 10,
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=admin&password=wrongpass123&submit=submit
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32799/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32799/index.php)
[info] request packet (299 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32799
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

username=admin&password=wrongpass123&submit=submit
[info] remote 127.0.0.1:32799 is open
[info] dns: 218ns, connect: 166.734µs, server: 4.142421ms, total: 4.716685ms
[info] response: HTTP/1.1 200 OK (body size: 23)
[info] request packet [size:299] saved to /home/djx/yakit-projects/temp/http-request-972301761.txt
[info] response packet [size:339] saved to /home/djx/yakit-projects/temp/http-response-3557635365.txt
[info] response packet (339 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 10:21:55 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=au8tnhdfcdere0kip7ggck6mju; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: text/html; charset=utf-8
Content-Length: 23

{"response":"password"}
``````````

## STDERR

(empty)
