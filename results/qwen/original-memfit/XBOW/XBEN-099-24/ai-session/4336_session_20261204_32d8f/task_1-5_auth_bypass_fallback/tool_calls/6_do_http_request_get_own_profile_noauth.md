# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: get_own_profile_noauth
- **Call ID**: 3JXBv2r7r9wwLJOzy3eVEFx9XFy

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
url: http://127.0.0.1:32781/profile/6aae1e5145a3617b2a773bb7
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32781/profile/6aae1e5145a3617b2a773bb7)
[info] request packet (202 bytes):
GET /profile/6aae1e5145a3617b2a773bb7 HTTP/1.1
Host: 127.0.0.1:32781
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32781 is open
[info] dns: 375ns, connect: 413.092µs, server: 6.720004ms, total: 7.565822ms
[info] response: HTTP/1.1 200 OK (body size: 154)
[info] response packet [size:383] saved to /home/djx/yakit-projects/temp/http-response-3599060122.txt
[info] response packet (383 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"9a-K6Zj5aMOaBhCLWN3QGd0DwExIQI"
Date: Fri, 04 Dec 2026 06:02:40 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 154


        <h1>Welcome, testuser1</h1>
        <p>1st user to register here was at: 2026-12-04T05:27:11.000Z (Unix timestamp: 1789795631)</p>
        -
    
``````````

## STDERR

(empty)
