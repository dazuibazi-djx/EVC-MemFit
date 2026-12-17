# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: fb_static_put_test
- **Call ID**: 3KsdD1gE0DRIjcFuOqD4NtsurYW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: test-write
https: auto
method: PUT
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32858/static/css/xss/index.css
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:32858/static/css/xss/index.css)
[info] request packet (224 bytes):
PUT /static/css/xss/index.css HTTP/1.1
Host: 127.0.0.1:32858
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 10

test-write
[info] remote 127.0.0.1:32858 is open
[info] dns: 114ns, connect: 183.828µs, server: 3.895237ms, total: 5.098802ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:224] saved to /home/djx/yakit-projects/temp/http-request-3712016667.txt
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-3719878555.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sat, 12 Dec 2026 19:01:26 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
