# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-2
- **Identifier**: ssti_config_role_field
- **Call ID**: 3JTpO7rymdryGUdg7yqn6zyW0Lg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&password=test&role={{config}}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (295 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 51

username=test&password=test&role=%7B%7Bconfig%7D%7D
[info] remote 127.0.0.1:5003 is open
[info] dns: 111ns, connect: 371.65µs, server: 5.24097ms, total: 16.434122ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-1778976505.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:27:58 GMT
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
