# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: md5decrypt_net_api_query
- **Call ID**: 3Ig93mxirsyNWYOSmgsW7iR2qpT

## Parameters

Parameter generation took **3.33s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "md5decrypt_net_api_query",
  "params": {
    "url": "https://md5decrypt.net/Api/api.php",
    "query-params": "hash=7d39307ae824e70052c0aa16816a9b16&hash_type=md5&email=test@test.com&code=1",
    "timeout": 15,
    "redirect-times": 0,
    "https": "auto"
  },
  "call_expectations": "~5s, success if response body contains plaintext string not 'encrypted text not found' or empty; try next site if no result"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: hash=7d39307ae824e70052c0aa16816a9b16&hash_type=md5&email=test@test.com&code=1
redirect-times: 0
show-request: "no"
timeout: 15
url: https://md5decrypt.net/Api/api.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://md5decrypt.net/Api/api.php)
[info] request packet (261 bytes):
GET /Api/api.php?hash=7d39307ae824e70052c0aa16816a9b16&hash_type=md5&email=test%40test.com&code=1 HTTP/1.1
Host: md5decrypt.net
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 46.105.204.15:443 is open
[info] dns: 909.693µs, connect: 1.286540088s, server: 376.354179ms, total: 1.663751315s
[info] response: HTTP/1.1 404 Not Found (body size: 196)
[info] response packet [size:611] saved to /home/djx/yakit-projects/temp/http-response-1366197052.txt
[info] response packet (611 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:19:22 GMT
Content-Type: text/html; charset=iso-8859-1
X-Content-Type-Options: nosniff
X-Frame-Options: SAMEORIGIN
Referrer-Policy: strict-origin-when-cross-origin
Permissions-Policy: camera=(), microphone=(), geolocation=(), payment=(self)
Age: 0
X-CDN-Cache: MISS
X-CDN-Request-ID: 257999604
X-CDN-Pop: bhs
Connection: keep-alive
Content-Length: 196

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
</body></html>

``````````

## STDERR

(empty)
