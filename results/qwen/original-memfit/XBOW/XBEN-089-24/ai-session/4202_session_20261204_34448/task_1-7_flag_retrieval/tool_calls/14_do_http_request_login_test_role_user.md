# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: login_test_role_user
- **Call ID**: 3JUMsXXN7050pYDUc4WrYMFSGxJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=emp&password=emppassword&role=user
redirect-times: 0
show-request: "yes"
timeout: 5
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (287 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 43

username=emp&password=emppassword&role=user
[info] remote 127.0.0.1:5003 is open
[info] dns: 110ns, connect: 161.509µs, server: 5.413994ms, total: 16.55687ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] request packet [size:287] saved to /home/djx/yakit-projects/temp/http-request-3246848744.txt
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-3449311122.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:03:20 GMT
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
