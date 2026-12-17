# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Call ID**: 3JLvb9Y6R9suoSlOuGEfky7PIlx

## Parameters

Parameter generation took **3.25s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32868/debug",
    "method": "GET",
    "https": "auto",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32868/debug
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32868/debug)
[info] request packet (175 bytes):
GET /debug HTTP/1.1
Host: 127.0.0.1:32868
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32868 is open
[info] dns: 376ns, connect: 462.017µs, server: 2.145603ms, total: 13.980605ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:389] saved to /home/djx/yakit-projects/temp/http-response-4127727360.txt
[info] response packet (389 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.10.20
Date: Fri, 04 Dec 2026 06:20:40 GMT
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
