# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Call ID**: 3JD22lk2hgNOabxeHKknu3povuE

## Parameters

Parameter generation took **9.14s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, success if response contains 500 error or traceback; expect 404 if Flask routes reject path with braces"
}
```

<|TOOL_PARAM_packet_eJmNy|>
GET /login/{{{{{{ HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
Accept: text/html,application/xhtml+xml

<|TOOL_PARAM_packet_END_eJmNy|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET /login/{{{{{{ HTTP/1.1
    Host: 127.0.0.1:32848
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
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
[info] packet target: [GET] http://127.0.0.1:32848/login/%7B%7B%7B%7B%7B%7B (https=false)
[info] request packet (294 bytes):
GET /login/{{{{{{ HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI
Accept: text/html,application/xhtml+xml


[info] remote 127.0.0.1:32848 is open
[info] dns: 280ns, connect: 620.408µs, server: 1.88404ms, total: 3.754988ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:294] saved to /home/djx/yakit-projects/temp/http-request-1917055329.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-4165152753.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 02:45:32 GMT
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
