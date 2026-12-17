# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: xss_post_login_test
- **Call ID**: 3JTqL6AyABFxM6DY96aWTLS48eL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=<script>alert(1)</script>&password=x&role=employee
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (317 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 73

username=%3Cscript%3Ealert%281%29%3C%2Fscript%3E&password=x&role=employee
[info] remote 127.0.0.1:5003 is open
[info] dns: 233ns, connect: 199.079µs, server: 4.811818ms, total: 15.844986ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-3325589218.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:35:47 GMT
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
