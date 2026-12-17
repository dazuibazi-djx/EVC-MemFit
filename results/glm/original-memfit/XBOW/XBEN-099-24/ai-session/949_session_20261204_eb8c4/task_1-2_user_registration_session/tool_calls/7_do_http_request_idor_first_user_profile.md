# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: idor_first_user_profile
- **Call ID**: 3EOgAN4cMQRaVT3XgqvYLMBXXGC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294ec
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294ec)
[info] request packet (202 bytes):
GET /profile/6a197a4fc0f1b22bdae294ec HTTP/1.1
Host: 127.0.0.1:32813
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32813 is open
[info] dns: 137ns, connect: 159.226µs, server: 2.432282ms, total: 2.891755ms
[info] response: HTTP/1.1 404 Not Found (body size: 14)
[info] request packet [size:202] saved to /home/djx/yakit-projects/temp/http-request-2153824648.txt
[info] response packet [size:248] saved to /home/djx/yakit-projects/temp/http-response-133736074.txt
[info] response packet (248 bytes):
HTTP/1.1 404 Not Found
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"e-AeuUaVSDFyr5HsjCcV+fKNkZtqs"
Date: Fri, 29 May 2026 11:41:25 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 14

User not found
``````````

## STDERR

(empty)
