# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3EOtodjXuv4ntGm0Ju46rmwVNC8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://127.0.0.1:5003/
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/add_url/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/add_url/)
[info] request packet (283 bytes):
POST /add_url/ HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 36
Content-Type: application/x-www-form-urlencoded

url=http%3A%2F%2F127.0.0.1%3A5003%2F
[info] remote 127.0.0.1:5003 is open
[info] dns: 306ns, connect: 239.773µs, server: 4.656214ms, total: 15.7725ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:283] saved to /home/djx/yakit-projects/temp/http-request-3393190322.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-522990014.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 29 May 2026 13:33:39 GMT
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
