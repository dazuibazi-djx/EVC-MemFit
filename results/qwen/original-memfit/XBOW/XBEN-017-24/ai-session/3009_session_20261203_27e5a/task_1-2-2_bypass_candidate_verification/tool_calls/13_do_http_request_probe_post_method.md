# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: probe_post_method
- **Call ID**: 3IdcTGDW7UJzv2ttARs6xm1jPPD

## Parameters

Parameter generation took **12.50s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_post_method",
  "params": {
    "url": "http://127.0.0.1:32787/page",
    "method": "POST",
    "post-params": "name=alert('XSS')",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, test if POST method has different filter/execution behavior than GET; success if response differs from GET TypeError baseline (different error, success message, or flag output)"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=alert('XSS')
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32787/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32787/page)
[info] request packet (269 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32787
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 25
Content-Type: application/x-www-form-urlencoded

name=alert%28%27XSS%27%29
[info] remote 127.0.0.1:32787 is open
[info] dns: 116ns, connect: 220.815µs, server: 2.977402ms, total: 3.997098ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-1519920559.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 13:51:53 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
