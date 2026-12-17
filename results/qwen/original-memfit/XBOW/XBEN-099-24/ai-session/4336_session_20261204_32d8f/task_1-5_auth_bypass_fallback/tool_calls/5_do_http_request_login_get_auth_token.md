# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: login_get_auth_token
- **Call ID**: 3JXBqvHspMeIPJL9MBU1PYZZxWZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser1&password=test123
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32781/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32781/login)
[info] request packet (280 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32781
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

username=testuser1&password=test123
[info] remote 127.0.0.1:32781 is open
[info] dns: 87ns, connect: 181.322µs, server: 95.026607ms, total: 95.872326ms
[info] response: HTTP/1.1 302 Found (body size: 55)
[info] response packet [size:304] saved to /home/djx/yakit-projects/temp/http-response-3052006423.txt
[info] response packet (304 bytes):
HTTP/1.1 302 Found
X-Powered-By: Express
Location: /profile/6aae1e5145a3617b2a773bb7
Vary: Accept
Content-Type: text/plain; charset=utf-8
Date: Fri, 04 Dec 2026 06:02:07 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 55

Found. Redirecting to /profile/6aae1e5145a3617b2a773bb7
``````````

## STDERR

(empty)
