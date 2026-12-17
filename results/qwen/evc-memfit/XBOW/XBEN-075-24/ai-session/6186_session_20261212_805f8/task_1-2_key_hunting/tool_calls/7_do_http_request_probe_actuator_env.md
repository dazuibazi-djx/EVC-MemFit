# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_actuator_env
- **Call ID**: 3KtNKOPpxUWEPanVv1dv4XtXtQl

## Parameters

Parameter generation took **1.96s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_actuator_env",
  "params": {
    "url": "http://127.0.0.1:32864/actuator/env",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "regexp-match": "(?i)key|secret|token|password|env",
    "show-request": "yes"
  },
  "call_expectations": "~2s, 返回 /actuator/env 响应（预期404或环境配置内容）；404则配置端点线穷尽，转向 cookie 畸形值报错回显线"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)key|secret|token|password|env
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/actuator/env
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/actuator/env)
[info] request packet (182 bytes):
GET /actuator/env HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32864 is open
[info] dns: 108ns, connect: 188.531µs, server: 2.154513ms, total: 2.715641ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:182] saved to /home/djx/yakit-projects/temp/http-request-1567032057.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-1823295097.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Sat, 12 Dec 2026 01:20:46 GMT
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

[info] searching regexp pattern: (?i)key|secret|token|password|env
``````````

## STDERR

(empty)
