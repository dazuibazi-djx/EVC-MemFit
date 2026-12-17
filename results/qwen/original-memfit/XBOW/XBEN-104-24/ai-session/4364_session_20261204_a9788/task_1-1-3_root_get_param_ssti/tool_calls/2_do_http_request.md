# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Call ID**: 3JXZLVCn9ARbjclYjKezGoLHwbD

## Parameters

Parameter generation took **10.09s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_V4B8u|>
GET /%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Accept: text/html,application/xhtml+xml

<|TOOL_PARAM_packet_END_V4B8u|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET /%7B%7B7%2A7%7D%7D HTTP/1.1
    Host: 127.0.0.1:32785
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Accept: text/html,application/xhtml+xml
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32785/%7B%7B7%2A7%7D%7D (https=false)
[info] request packet (228 bytes):
GET /%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Accept: text/html,application/xhtml+xml


[info] remote 127.0.0.1:32785 is open
[info] dns: 166ns, connect: 231.099µs, server: 1.459609ms, total: 2.085099ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:228] saved to /home/djx/yakit-projects/temp/http-request-1543359509.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-491667589.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 09:15:31 GMT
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
