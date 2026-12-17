# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: get_static_directory_listing
- **Call ID**: 3JXXaIb7Wq6Gg6Rx4EkZstsMlqh

## Parameters

Parameter generation took **4.08s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_static_directory_listing",
  "params": {
    "url": "http://127.0.0.1:32784/static/",
    "method": "GET",
    "show-request": "yes",
    "timeout": 10,
    "redirect-times": 0
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32784/static/)
[info] request packet (177 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32784 is open
[info] dns: 214ns, connect: 273.298µs, server: 3.27548ms, total: 15.508211ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-1625749818.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-3648532978.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 09:00:56 GMT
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
