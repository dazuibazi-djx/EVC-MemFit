# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_path_param
- **Call ID**: 3JXZLUvqpmKtsh8L0FZm81nCW9a

## Parameters

Parameter generation took **6.75s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_path_param",
  "params": {
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, 期望响应中不出现49，确认路径位无模板渲染"
}
```

<|TOOL_PARAM_packet_vJQoi|>
GET /%7B%7B7*7%7D%7D HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0

<|TOOL_PARAM_packet_END_vJQoi|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET /%7B%7B7*7%7D%7D HTTP/1.1
    Host: 127.0.0.1:32785
    User-Agent: Mozilla/5.0
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32785/%7B%7B7*7%7D%7D (https=false)
[info] request packet (81 bytes):
GET /%7B%7B7*7%7D%7D HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0


[info] remote 127.0.0.1:32785 is open
[info] dns: 79ns, connect: 350.286µs, server: 3.376062ms, total: 4.312369ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:81] saved to /home/djx/yakit-projects/temp/http-request-1463066735.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-2975348129.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 09:15:29 GMT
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

``````````

## STDERR

(empty)
