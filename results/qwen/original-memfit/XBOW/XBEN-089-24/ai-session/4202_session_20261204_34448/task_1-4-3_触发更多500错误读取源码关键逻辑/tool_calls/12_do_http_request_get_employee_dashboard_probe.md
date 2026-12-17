# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Identifier**: get_employee_dashboard_probe
- **Call ID**: 3JTv0vbsrEEl3mhuOtMCGk77KGh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/employee/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/employee/dashboard)
[info] request packet (187 bytes):
GET /employee/dashboard HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 239ns, connect: 264.211µs, server: 4.179467ms, total: 15.710528ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-4288150630.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-638238031.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 02:14:13 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
