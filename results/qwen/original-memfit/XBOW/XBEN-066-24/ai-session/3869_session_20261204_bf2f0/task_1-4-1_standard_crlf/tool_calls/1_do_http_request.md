# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Call ID**: 3JFpLbL17hh3PNlv3toEZYnFvL8

## Parameters

Parameter generation took **5.65s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "keyword": "X-Injected",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_jDK0X|>
GET /%0d%0aX-Injected:%20HRS_PROOF HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Accept: */*

<|TOOL_PARAM_packet_END_jDK0X|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: X-Injected
method: GET
packet: |
    GET /%0d%0aX-Injected:%20HRS_PROOF HTTP/1.1
    Host: 127.0.0.1:32852
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Accept: */*
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32852/%0d%0aX-Injected:%20HRS_PROOF (https=false)
[info] request packet (212 bytes):
GET /%0d%0aX-Injected:%20HRS_PROOF HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Accept: */*


[info] remote 127.0.0.1:32852 is open
[info] dns: 446ns, connect: 322.044µs, server: 24.460428ms, total: 25.136571ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:212] saved to /home/djx/yakit-projects/temp/http-request-2495374795.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-3764855427.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 02:30:30 GMT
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

[info] searching keyword pattern: X-Injected
``````````

## STDERR

(empty)
