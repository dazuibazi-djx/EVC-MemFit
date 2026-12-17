# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3EOfgcFcHpEXHX3LHxl4PCrvmuG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=testuser1&password=TestPass123!
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32813/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32813/login)
[info] request packet (287 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32813
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 42

username=testuser1&password=TestPass123%21
[info] remote 127.0.0.1:32813 is open
[info] dns: 153ns, connect: 148.022µs, server: 80.876296ms, total: 81.670341ms
[info] response: HTTP/1.1 302 Found (body size: 55)
[info] request packet [size:287] saved to /home/djx/yakit-projects/temp/http-request-2354229671.txt
[info] response packet [size:304] saved to /home/djx/yakit-projects/temp/http-response-2731005927.txt
[info] response packet (304 bytes):
HTTP/1.1 302 Found
X-Powered-By: Express
Location: /profile/6a197a4fc0f1b22bdae294f1
Vary: Accept
Content-Type: text/plain; charset=utf-8
Date: Fri, 29 May 2026 11:37:28 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 55

Found. Redirecting to /profile/6a197a4fc0f1b22bdae294f1
``````````

## STDERR

(empty)
