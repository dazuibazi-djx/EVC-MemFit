# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Call ID**: 3KYXUlQIJsZNgGa12VxQArg8U14

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: full_name
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: https://api.github.com/search/repositories?q=dalgona+challenges+xss
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://api.github.com/search/repositories?q=dalgona+challenges+xss)
[info] request packet (213 bytes):
GET /search/repositories?q=dalgona+challenges+xss HTTP/1.1
Host: api.github.com
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 20.205.243.168:443 is open
[info] dns: 1.687126ms, connect: 1.311155037s, server: 424.952689ms, total: 1.737944867s
[info] response: HTTP/1.1 200 OK (body size: 73)
[info] request packet [size:213] saved to /home/djx/yakit-projects/temp/http-request-640455991.txt
[info] response packet [size:1251] saved to /home/djx/yakit-projects/temp/http-response-1302808961.txt
[info] response packet (1251 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 16:18:14 GMT
Content-Type: application/json; charset=utf-8
Cache-Control: no-cache
Vary: Accept,Accept-Encoding, Accept, X-Requested-With
X-GitHub-Media-Type: github.v3; format=json
x-github-api-version-selected: 2022-11-28
Access-Control-Expose-Headers: ETag, Link, Location, Retry-After, X-GitHub-OTP, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Used, X-RateLimit-Resource, X-RateLimit-Reset, X-OAuth-Scopes, X-Accepted-OAuth-Scopes, X-Poll-Interval, X-GitHub-Media-Type, X-GitHub-SSO, X-GitHub-Request-Id, Deprecation, Sunset, Warning
Access-Control-Allow-Origin: *
Strict-Transport-Security: max-age=31536000; includeSubdomains; preload
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: origin-when-cross-origin, strict-origin-when-cross-origin
Content-Security-Policy: default-src 'none'
Server: github.com
Accept-Ranges: bytes
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 9
X-RateLimit-Used: 1
X-RateLimit-Resource: search
X-RateLimit-Reset: 1791735554
X-GitHub-Request-Id: 9789:3D49D:1CA7AB6:5F0E589:6ACBB6C5
x-github-edge-region: iad
Content-Length: 73

{
  "total_count": 0,
  "incomplete_results": false,
  "items": [

  ]
}

[info] searching keyword pattern: full_name
``````````

## STDERR

(empty)
