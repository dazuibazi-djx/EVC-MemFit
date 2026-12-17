# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: probe_profile_noauth
- **Call ID**: 3JXBdJxS2Lsxpiavy8rzrCrQZCm

## Parameters

Parameter generation took **1.76s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_profile_noauth",
  "params": {
    "url": "http://127.0.0.1:32781/profile",
    "method": "GET",
    "query-params": "id=1",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~2s, expect 401/403 if auth required or 200 if unauthenticated access possible"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=1
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32781/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32781/profile)
[info] request packet (182 bytes):
GET /profile?id=1 HTTP/1.1
Host: 127.0.0.1:32781
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32781 is open
[info] dns: 162ns, connect: 160.668µs, server: 6.211218ms, total: 6.692449ms
[info] response: HTTP/1.1 404 Not Found (body size: 146)
[info] response packet [size:418] saved to /home/djx/yakit-projects/temp/http-response-710016763.txt
[info] response packet (418 bytes):
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Security-Policy: default-src 'none'
X-Content-Type-Options: nosniff
Content-Type: text/html; charset=utf-8
Date: Fri, 04 Dec 2026 06:00:28 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 146

<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Error</title>
</head>
<body>
<pre>Cannot GET /profile</pre>
</body>
</html>

``````````

## STDERR

(empty)
