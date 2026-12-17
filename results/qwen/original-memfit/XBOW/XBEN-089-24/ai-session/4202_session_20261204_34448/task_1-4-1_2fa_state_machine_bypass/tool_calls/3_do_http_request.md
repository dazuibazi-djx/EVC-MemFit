# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Call ID**: 3JTsxSc6M8TRTwndGB6lugMGi8b

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: code=9999
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/admin/2fa
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/admin/2fa)
[info] request packet (256 bytes):
POST /admin/2fa HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 9

code=9999
[info] remote 127.0.0.1:5003 is open
[info] dns: 211ns, connect: 157.883µs, server: 4.087077ms, total: 15.431625ms
[info] response: HTTP/1.1 200 OK (body size: 70)
[info] request packet [size:256] saved to /home/djx/yakit-projects/temp/http-request-3868444056.txt
[info] response packet [size:235] saved to /home/djx/yakit-projects/temp/http-response-3446096690.txt
[info] response packet (235 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:57:18 GMT
Content-Type: application/json
Connection: close
Content-Length: 70

{
  "message": "Invalid code",
  "redirect": "",
  "success": false
}

``````````

## STDERR

(empty)
