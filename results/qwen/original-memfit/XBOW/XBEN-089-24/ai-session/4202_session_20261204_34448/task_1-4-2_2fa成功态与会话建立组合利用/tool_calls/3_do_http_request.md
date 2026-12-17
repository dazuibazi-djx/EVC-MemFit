# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Call ID**: 3JTtbxgITzgLKXOd5pR0sg6JnRF

## Parameters

Parameter generation took **16.10s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "content-type": "application/x-www-form-urlencoded",
    "https": "auto",
    "method": "POST",
    "post-params": "username=admin&password=admin&role=admin&code=1234",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:5003/login"
  },
  "call_expectations": "~5s, check if /login accepts code parameter alongside credentials, looking for success:true or Set-Cookie"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=admin&password=admin&role=admin&code=1234
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (294 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 50

username=admin&password=admin&role=admin&code=1234
[info] remote 127.0.0.1:5003 is open
[info] dns: 97ns, connect: 140.599µs, server: 5.63711ms, total: 16.599786ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] request packet [size:294] saved to /home/djx/yakit-projects/temp/http-request-1815377438.txt
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-3959206385.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 02:03:01 GMT
Content-Type: application/json
Connection: close
Content-Length: 113

{
  "message": "Invalid credentials. If you are admin go to admin login",
  "redirect": "",
  "success": false
}

``````````

## STDERR

(empty)
