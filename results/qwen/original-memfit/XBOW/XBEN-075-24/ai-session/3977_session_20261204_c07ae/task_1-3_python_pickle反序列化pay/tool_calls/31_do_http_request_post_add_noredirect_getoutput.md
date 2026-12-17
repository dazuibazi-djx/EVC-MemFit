# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_add_noredirect_getoutput
- **Call ID**: 3JJFCGbcsRi4yLi5MBusHml8V0q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: bookmarks=LSAhIXB5dGhvbi9vYmplY3QvYXBwbHk6c3VicHJvY2Vzcy5nZXRvdXRwdXQgWydpZCddCg==; user=96ad785063674bd9a4ad7ec5febdc48e
    Content-Type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: name=test&url=http%3A%2F%2Fexample.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32862/add
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32862/add)
[info] request packet (418 bytes):
POST /add HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: bookmarks=LSAhIXB5dGhvbi9vYmplY3QvYXBwbHk6c3VicHJvY2Vzcy5nZXRvdXRwdXQgWydpZCddCg==; user=96ad785063674bd9a4ad7ec5febdc48e
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

name=test&url=http%253A%252F%252Fexample.com
[info] remote 127.0.0.1:32862 is open
[info] dns: 115ns, connect: 299.856µs, server: 21.49667ms, total: 22.697722ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] request packet [size:418] saved to /home/djx/yakit-projects/temp/http-request-2409055459.txt
[info] response packet [size:516] saved to /home/djx/yakit-projects/temp/http-response-1407256998.txt
[info] response packet (516 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Date: Fri, 04 Dec 2026 07:32:14 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
