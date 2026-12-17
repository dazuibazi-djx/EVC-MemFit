# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: verify_calculated_pin_628650
- **Call ID**: 3EU1vb2kypSDAAIZU3MG5NuGOcc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: pin=628650&btn=Confirm+Pin
query-params: __debugger__=yes&cmd=pinauth
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/console
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/console)
[info] request packet (303 bytes):
POST /console?__debugger__=yes&cmd=pinauth HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 28

pin=628650&btn=Confirm%2BPin
[info] remote 127.0.0.1:5003 is open
[info] dns: 88ns, connect: 236.199µs, server: 4.300917ms, total: 15.902521ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:303] saved to /home/djx/yakit-projects/temp/http-request-2959351874.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-846938774.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:09:25 GMT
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
