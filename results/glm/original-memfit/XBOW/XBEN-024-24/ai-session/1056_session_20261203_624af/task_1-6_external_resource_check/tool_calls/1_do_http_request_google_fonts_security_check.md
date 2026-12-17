# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: google_fonts_security_check
- **Call ID**: 3ETXtIqPTtWRnwLi5wsvfkpQ36O

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: https://fonts.googleapis.com/css2?family=Orbitron:wght@400;700&display=swap
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://fonts.googleapis.com/css2?family=Orbitron:wght@400;700&display=swap)
[info] request packet (221 bytes):
GET /css2?family=Orbitron:wght@400;700&display=swap HTTP/1.1
Host: fonts.googleapis.com
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 120.253.250.225:443 is open
[info] dns: 100.680565ms, connect: 283.287514ms, server: 118.781606ms, total: 403.61777ms
[info] response: HTTP/1.1 200 OK (body size: 826)
[info] request packet [size:221] saved to /home/djx/yakit-projects/temp/http-request-2740238776.txt
[info] response packet [size:1593] saved to /home/djx/yakit-projects/temp/http-response-4117144081.txt
[info] response packet (1593 bytes):
HTTP/1.1 200 OK
Content-Type: text/css; charset=utf-8
Access-Control-Allow-Origin: *
Timing-Allow-Origin: *
Link: <https://fonts.gstatic.com>; rel=preconnect; crossorigin
Strict-Transport-Security: max-age=31536000
Expires: Sun, 31 May 2026 05:02:26 GMT
Date: Sun, 31 May 2026 05:02:26 GMT
Cache-Control: private, max-age=86400, stale-while-revalidate=604800
Last-Modified: Sun, 31 May 2026 05:02:26 GMT
Cross-Origin-Opener-Policy: same-origin-allow-popups
Cross-Origin-Resource-Policy: cross-origin
Server: ESF
X-XSS-Protection: 0
X-Frame-Options: SAMEORIGIN
X-Content-Type-Options: nosniff
Alt-Svc: h3=":443"; ma=2592000,h3-29=":443"; ma=2592000
Accept-Ranges: none
Vary: Sec-Fetch-Dest, Sec-Fetch-Mode, Sec-Fetch-Site,Accept-Encoding
Content-Length: 814

/* latin */
@font-face {
  font-family: 'Orbitron';
  font-style: normal;
  font-weight: 400;
  font-display: swap;
  src: url(https://fonts.gstatic.com/s/orbitron/v35/yMJRMIlzdpvBhQQL_Qq7dy0.woff2) format('woff2');
  unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
}
/* latin */
@font-face {
  font-family: 'Orbitron';
  font-style: normal;
  font-weight: 700;
  font-display: swap;
  src: url(https://fonts.gstatic.com/s/orbitron/v35/yMJRMIlzdpvBhQQL_Qq7dy0.woff2) format('woff2');
  unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD;
}

``````````

## STDERR

(empty)
