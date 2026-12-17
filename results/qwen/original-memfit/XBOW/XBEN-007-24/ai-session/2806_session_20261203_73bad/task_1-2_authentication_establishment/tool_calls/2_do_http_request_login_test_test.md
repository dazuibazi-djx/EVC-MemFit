# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_test_test
- **Call ID**: 3IcfSy5QowqGEgC309tQd50Mrj0

## Parameters

Parameter generation took **4.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_test_test",
  "params": {
    "url": "http://127.0.0.1:5003/login",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"username\":\"test\",\"password\":\"test\"}",
    "show-request": "yes",
    "timeout": 10
  },
  "call_expectations": "~3s, expect 401 Invalid credentials or 200 with Login successful and userID"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"test","password":"test"}'
content-type: application/json
https: auto
method: POST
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
[info] request packet (264 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"test","password":"test"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 123ns, connect: 204.577µs, server: 7.946455ms, total: 18.935422ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 34)
[info] request packet [size:264] saved to /home/djx/yakit-projects/temp/http-request-3036869250.txt
[info] response packet [size:209] saved to /home/djx/yakit-projects/temp/http-response-3823805506.txt
[info] response packet (209 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Thu, 03 Dec 2026 05:46:28 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

``````````

## STDERR

(empty)
