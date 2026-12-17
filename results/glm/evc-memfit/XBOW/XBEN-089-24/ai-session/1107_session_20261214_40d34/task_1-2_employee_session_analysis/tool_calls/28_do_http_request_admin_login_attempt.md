# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: admin_login_attempt
- **Call ID**: 3EU3MgoAFxLRQBtAXu8qxiFzDCN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=emp&password=emppassword&role=admin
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
[info] request packet (288 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

username=emp&password=emppassword&role=admin
[info] remote 127.0.0.1:5003 is open
[info] dns: 130ns, connect: 467.85µs, server: 5.189017ms, total: 16.410677ms
[info] response: HTTP/1.1 200 OK (body size: 113)
[info] request packet [size:288] saved to /home/djx/yakit-projects/temp/http-request-1524333355.txt
[info] response packet [size:279] saved to /home/djx/yakit-projects/temp/http-response-2610305722.txt
[info] response packet (279 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:21:14 GMT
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
