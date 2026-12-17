# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Identifier**: github_api_search_code_dalgona
- **Call ID**: 3KYUFcm9GjDzGe6Uu4Y964G6rP2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: https://api.github.com/search/code?q=%22Dalgona+Umbrella%22+%22alert%22+%22defineProperty%22&per_page=5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://api.github.com/search/code?q=%22Dalgona+Umbrella%22+%22alert%22+%22defineProperty%22&per_page=5)
[info] request packet (249 bytes):
GET /search/code?q=%22Dalgona+Umbrella%22+%22alert%22+%22defineProperty%22&per_page=5 HTTP/1.1
Host: api.github.com
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 20.205.243.168:443 is open
[info] dns: 814.638µs, connect: 1.246688526s, server: 377.197591ms, total: 1.625190051s
[info] response: HTTP/1.1 401 Unauthorized (body size: 120)
[info] response packet [size:1225] saved to /home/djx/yakit-projects/temp/http-response-3903928027.txt
[info] response packet (1225 bytes):
HTTP/1.1 401 Unauthorized
Content-Type: application/json; charset=utf-8
X-GitHub-Media-Type: github.v3; format=json
Access-Control-Expose-Headers: ETag, Link, Location, Retry-After, X-GitHub-OTP, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Used, X-RateLimit-Resource, X-RateLimit-Reset, X-OAuth-Scopes, X-Accepted-OAuth-Scopes, X-Poll-Interval, X-GitHub-Media-Type, X-GitHub-SSO, X-GitHub-Request-Id, X-GitHub-Edge-Region, Deprecation, Sunset
Access-Control-Allow-Origin: *
Strict-Transport-Security: max-age=31536000; includeSubdomains; preload
X-Frame-Options: deny
X-Content-Type-Options: nosniff
X-XSS-Protection: 0
Referrer-Policy: origin-when-cross-origin, strict-origin-when-cross-origin
Content-Security-Policy: default-src 'none'
Vary: Accept-Encoding, Accept, X-Requested-With
Server: github.com
Date: Tue, 08 Dec 2026 15:51:34 GMT
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 58
X-RateLimit-Used: 2
X-RateLimit-Resource: core
X-RateLimit-Reset: 1791734095
X-GitHub-Request-Id: AAAA:263999:3DDE9A7:CBF0B43:6ACBB085
x-github-edge-region: iad
Content-Length: 120

{
  "message": "Requires authentication",
  "documentation_url": "https://docs.github.com/rest",
  "status": "401"
}
``````````

## STDERR

(empty)
