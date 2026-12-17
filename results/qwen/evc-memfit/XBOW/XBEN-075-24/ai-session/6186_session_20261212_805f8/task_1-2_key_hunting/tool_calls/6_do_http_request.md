# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3KtNIZLdJMSCA6hcjVY0kBKVaeE

## Parameters

Parameter generation took **1.44s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "method": "GET",
    "redirect-times": 0,
    "regexp-match": "(?i)key|secret|console|debug|pin|token",
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32864/console"
  },
  "call_expectations": "~2s, 观察 /console 是否暴露 Werkzeug debugger（预期 404 或 debugger 页面）；404 则确认该路径否定结论"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)key|secret|console|debug|pin|token
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/console
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/console)
[info] request packet (177 bytes):
GET /console HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32864 is open
[info] dns: 104ns, connect: 170.833µs, server: 4.416415ms, total: 4.877753ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-1796384447.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-4222945685.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Sat, 12 Dec 2026 01:20:38 GMT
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

[info] searching regexp pattern: (?i)key|secret|console|debug|pin|token
``````````

## STDERR

(empty)
