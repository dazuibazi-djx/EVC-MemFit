# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: login_md5_hashed_password
- **Call ID**: 3JTnyCXxpwLYGIFRnb6pz5d8OOa

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=emp&password=5f4dcc3b5aa765d61d8327deb882cf99&role=employee
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (312 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 68

username=emp&password=5f4dcc3b5aa765d61d8327deb882cf99&role=employee
[info] remote 127.0.0.1:5003 is open
[info] dns: 125ns, connect: 153.759µs, server: 5.596526ms, total: 16.541142ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] request packet [size:312] saved to /home/djx/yakit-projects/temp/http-request-1295984750.txt
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-70563796.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:16:18 GMT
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
