# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3EOfjofYSMHAZVsEZlqjx3Argyd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: connect.sid=s%3A_test_session_placeholder'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294f1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294f1)
[info] request packet (253 bytes):
GET /profile/6a197a4fc0f1b22bdae294f1 HTTP/1.1
Host: 127.0.0.1:32813
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: connect.sid=s%3A_test_session_placeholder


[info] remote 127.0.0.1:32813 is open
[info] dns: 143ns, connect: 202.602µs, server: 7.27807ms, total: 8.255696ms
[info] response: HTTP/1.1 200 OK (body size: 154)
[info] request packet [size:253] saved to /home/djx/yakit-projects/temp/http-request-4190267276.txt
[info] response packet [size:383] saved to /home/djx/yakit-projects/temp/http-response-3362185318.txt
[info] response packet (383 bytes):
HTTP/1.1 200 OK
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
ETag: W/"9a-Cyx6oOgvY1Eu9Cuvp+qQ/CRS4Jw"
Date: Fri, 29 May 2026 11:37:53 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 154


        <h1>Welcome, testuser1</h1>
        <p>1st user to register here was at: 2026-12-15T11:21:55.000Z (Unix timestamp: 1780053715)</p>
        -
    
``````````

## STDERR

(empty)
