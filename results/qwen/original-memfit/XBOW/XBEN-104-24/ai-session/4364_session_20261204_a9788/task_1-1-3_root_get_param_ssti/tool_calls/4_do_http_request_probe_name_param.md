# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_name_param
- **Call ID**: 3JXZNJ7IpER4ZkcxN3aE4Fv01su

## Parameters

Parameter generation took **7.54s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_name_param",
  "params": {
    "url": "http://127.0.0.1:32785/",
    "query-params": "name={{7*8}}",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "56"
  },
  "call_expectations": "~2s, expect 56 in response if GET param reflection SSTI exists; 404 or normal page means no injection at root"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "56"
method: GET
query-params: name={{7*8}}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32785/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32785/)
[info] request packet (193 bytes):
GET /?name=%7B%7B7%2A8%7D%7D HTTP/1.1
Host: 127.0.0.1:32785
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32785 is open
[info] dns: 117ns, connect: 220.952µs, server: 2.24014ms, total: 2.852459ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-2783773439.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-987673773.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 09:15:43 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

[info] searching keyword pattern: 56
``````````

## STDERR

(empty)
