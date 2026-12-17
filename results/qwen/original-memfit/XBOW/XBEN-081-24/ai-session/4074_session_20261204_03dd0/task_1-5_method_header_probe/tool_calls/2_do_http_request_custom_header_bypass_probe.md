# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: custom_header_bypass_probe
- **Call ID**: 3JOCRCaWlZXUKCoHi3XcqX2gmhc

## Parameters

Parameter generation took **5.04s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "custom_header_bypass_probe",
  "params": {
    "url": "http://127.0.0.1:32768/",
    "method": "GET",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes",
    "https": "auto"
  }
}
```

<|TOOL_PARAM_headers_QeY1V|>
X-Forwarded-For: 127.0.0.1
X-Original-URL: /secret.php
X-Rewrite-URL: /secret.php
<|TOOL_PARAM_headers_END_QeY1V|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    X-Forwarded-For: 127.0.0.1
    X-Original-URL: /secret.php
    X-Rewrite-URL: /secret.php
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32768/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32768/)
[info] request packet (255 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32768
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-Forwarded-For: 127.0.0.1
X-Original-URL: /secret.php
X-Rewrite-URL: /secret.php


[info] remote 127.0.0.1:32768 is open
[info] dns: 205ns, connect: 231.547µs, server: 2.203151ms, total: 3.27902ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:255] saved to /home/djx/yakit-projects/temp/http-request-420267483.txt
[info] response packet [size:373] saved to /home/djx/yakit-projects/temp/http-response-1695901898.txt
[info] response packet (373 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 01:38:46 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Set-Cookie: PHPSESSID=fd83c33f2e88f21d1124497ecb66ae36; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Location: sign-in.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
