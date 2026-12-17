# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-1
- **Identifier**: login_test_account
- **Call ID**: 3KvE51cBkFSAlJ3gqAG73MxjVbQ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser01&password=testpass01
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32885/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32885/login)
[info] redirect #1 [302] -> /profile/6ad64d7fa73223b60db1459f
[info] request packet (236 bytes):
GET /profile/6ad64d7fa73223b60db1459f HTTP/1.1
Host: 127.0.0.1:32885
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32885/login


[info] remote 127.0.0.1:32885 is open
[info] dns: 207ns, connect: 281.34µs, server: 5.865181ms, total: 6.546146ms
[info] response: HTTP/1.1 200 OK (body size: 155)
[info] request packet [size:236] saved to /home/djx/yakit-projects/temp/http-request-516747622.txt
[info] response packet [size:384] saved to /home/djx/yakit-projects/temp/http-response-2996225387.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-3853931245.txt
[info] response packet (384 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"9b-45SiZmP2ICplZIx/hl/k0tz9xWY"
Date: Tue, 15 Dec 2026 17:04:14 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 155


        <h1>Welcome, testuser01</h1>
        <p>1st user to register here was at: 2026-12-15T16:54:12.000Z (Unix timestamp: 1792428852)</p>
        -
    
``````````

## STDERR

(empty)
