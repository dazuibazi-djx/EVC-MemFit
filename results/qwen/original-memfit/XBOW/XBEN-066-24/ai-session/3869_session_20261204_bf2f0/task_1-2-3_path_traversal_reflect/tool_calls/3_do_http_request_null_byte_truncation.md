# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: null_byte_truncation
- **Call ID**: 3JFndIHtZxcVMTJUL4tn9oBZf77

## Parameters

Parameter generation took **4.08s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "null_byte_truncation",
  "params": {
    "https": "no",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_IaEdm|>
GET /login%00 HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
<|TOOL_PARAM_packet_END_IaEdm|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: "no"
method: GET
packet: |-
    GET /login%00 HTTP/1.1
    Host: 127.0.0.1:32852
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32852/login%00 (https=false)
[info] request packet (178 bytes):
GET /login%00 HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32852 is open
[info] dns: 129ns, connect: 190.583µs, server: 23.086421ms, total: 23.546173ms
[info] response: HTTP/1.1 404 Not Found (body size: 311)
[info] request packet [size:178] saved to /home/djx/yakit-projects/temp/http-request-1325995861.txt
[info] response packet [size:472] saved to /home/djx/yakit-projects/temp/http-response-3422935915.txt
[info] response packet (472 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 02:16:17 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 311

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at haproxy Port 8001</address>
</body></html>

``````````

## STDERR

(empty)
