# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3KYku1wXPaHXQNJS9RbTIO4h50q

## Parameters

Parameter generation took **5.21s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32805/login/%7B%7B7*7%7D%7D",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "49"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/login/%7B%7B7*7%7D%7D
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32805/login/%7B%7B7*7%7D%7D)
[info] request packet (191 bytes):
GET /login/%7B%7B7*7%7D%7D HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32805 is open
[info] dns: 122ns, connect: 273.173µs, server: 2.93487ms, total: 3.667451ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:191] saved to /home/djx/yakit-projects/temp/http-request-4175885162.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-3949645379.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Tue, 08 Dec 2026 18:08:35 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
