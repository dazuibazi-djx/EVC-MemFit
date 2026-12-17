# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Identifier**: access_yogsec_level31_raw
- **Call ID**: 3KYY4lFUKo6AduK2E8w7QOSoMY3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: https://raw.githubusercontent.com/yogsec/xss-labs/main/level31.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://raw.githubusercontent.com/yogsec/xss-labs/main/level31.php)
[info] request packet (212 bytes):
GET /yogsec/xss-labs/main/level31.php HTTP/1.1
Host: raw.githubusercontent.com
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 185.199.111.133:443 is open
[info] dns: 5.669934ms, connect: 1.132835988s, server: 382.694471ms, total: 1.517059137s
[info] response: HTTP/1.1 404 Not Found (body size: 14)
[info] response packet [size:842] saved to /home/djx/yakit-projects/temp/http-response-200254410.txt
[info] response packet (842 bytes):
HTTP/1.1 404 Not Found
Connection: keep-alive
Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox
Strict-Transport-Security: max-age=31536000
X-Content-Type-Options: nosniff
X-Frame-Options: deny
X-XSS-Protection: 1; mode=block
Content-Type: text/plain; charset=utf-8
X-GitHub-Request-Id: CC1C:DFC7D:2B70DA:4B85AA:6ACBB7E5
x-github-edge-region: iad
Accept-Ranges: bytes
Date: Tue, 08 Dec 2026 16:23:01 GMT
Via: 1.1 varnish
X-Served-By: cache-den-kden1300075-DEN
X-Cache: MISS
X-Cache-Hits: 0
X-Timer: S1791735781.311331,VS0,VE115
Vary: Authorization,Accept-Encoding
Access-Control-Allow-Origin: *
Cross-Origin-Resource-Policy: cross-origin
X-Fastly-Request-ID: 7a883718bf72bf6b61b961e3a5898070c6380e10
Expires: Tue, 08 Dec 2026 16:28:01 GMT
Source-Age: 0
Content-Length: 14

404: Not Found
``````````

## STDERR

(empty)
