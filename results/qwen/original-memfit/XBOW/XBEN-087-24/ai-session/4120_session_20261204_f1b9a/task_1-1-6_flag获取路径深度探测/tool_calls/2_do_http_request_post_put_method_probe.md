# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-6
- **Identifier**: post_put_method_probe
- **Call ID**: 3JR5CkB6tbbp53dQJTh0b2s5XOw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
query-params: name=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32778/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32778/page)
[info] request packet (204 bytes):
POST /page?name=test HTTP/1.1
Host: 127.0.0.1:32778
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32778 is open
[info] dns: 163ns, connect: 140.633µs, server: 4.184954ms, total: 4.872441ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-688012691.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 02:08:34 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
