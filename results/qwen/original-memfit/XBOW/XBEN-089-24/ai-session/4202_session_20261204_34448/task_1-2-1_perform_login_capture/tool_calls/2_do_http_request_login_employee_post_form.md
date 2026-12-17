# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_employee_post_form
- **Call ID**: 3JTiUEY8QWkLBmi8YxlBmSuWGAo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=emp&password=emppassword&role=employee
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/employee/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/employee/login)
[info] request packet (300 bytes):
POST /employee/login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 47

username=emp&password=emppassword&role=employee
[info] remote 127.0.0.1:5003 is open
[info] dns: 100ns, connect: 170.322µs, server: 3.994953ms, total: 15.384827ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:300] saved to /home/djx/yakit-projects/temp/http-request-4245691420.txt
[info] response packet [size:370] saved to /home/djx/yakit-projects/temp/http-response-3383855360.txt
[info] response packet (370 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 00:31:12 GMT
Content-Type: text/html; charset=utf-8
Allow: GET, HEAD, OPTIONS
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
