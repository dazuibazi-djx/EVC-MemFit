# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Identifier**: options_star_check
- **Call ID**: 3JX7AXuU8wGOO7wZCS7mELkXD2w

## Parameters

Parameter generation took **3.51s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "options_star_check",
  "params": {
    "https": "no",
    "keyword": "Allow",
    "timeout": 5,
    "show-request": "yes",
    "redirect-times": 0
  }
}
```

<|TOOL_PARAM_packet_SKcF3|>
OPTIONS * HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0
Connection: close

<|TOOL_PARAM_packet_END_SKcF3|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: "no"
keyword: Allow
method: GET
packet: |
    OPTIONS * HTTP/1.1
    Host: 127.0.0.1:32780
    User-Agent: Mozilla/5.0
    Connection: close
redirect-times: 0
show-request: "yes"
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [OPTIONS] http://127.0.0.1:32780/* (https=false)
[info] request packet (89 bytes):
OPTIONS * HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0
Connection: close


[info] remote 127.0.0.1:32780 is open
[info] dns: 150ns, connect: 125.745µs, server: 734.75µs, total: 1.528629ms
[info] response: HTTP/1.1 400 Bad Request (body size: 157)
[info] request packet [size:89] saved to /home/djx/yakit-projects/temp/http-request-1222864440.txt
[info] response packet [size:309] saved to /home/djx/yakit-projects/temp/http-response-79786709.txt
[info] response packet (309 bytes):
HTTP/1.1 400 Bad Request
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:23:45 GMT
Content-Type: text/html
Connection: close
Content-Length: 157

<html>
<head><title>400 Bad Request</title></head>
<body>
<center><h1>400 Bad Request</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>

[info] searching keyword pattern: Allow
``````````

## STDERR

(empty)
