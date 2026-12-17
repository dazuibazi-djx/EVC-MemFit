# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_demo_demo
- **Call ID**: 3KXTz6F7fDsN7frJKezB6z4q6sc

## Parameters

Parameter generation took **10.27s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_demo_demo",
  "params": {
    "method": "POST",
    "url": "http://127.0.0.1:5003/login",
    "content-type": "application/json",
    "body": "{\"username\":\"demo\",\"password\":\"demo\"}",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, expect 401 if demo/demo not valid; if 200 check for userID in response and Set-Cookie header"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"demo","password":"demo"}'
content-type: application/json
https: auto
method: POST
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
[info] request packet (264 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"demo","password":"demo"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 94ns, connect: 140.969µs, server: 7.478231ms, total: 18.534314ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 34)
[info] request packet [size:264] saved to /home/djx/yakit-projects/temp/http-request-102149266.txt
[info] response packet [size:209] saved to /home/djx/yakit-projects/temp/http-response-2758376423.txt
[info] response packet (209 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:19:44 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

``````````

## STDERR

(empty)
