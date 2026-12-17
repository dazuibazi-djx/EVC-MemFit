# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3ELR6Tmu4A7iBdbJcNmP1dAqPM5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32791
concurrent: 10
delay-seconds: 0
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMSwidXNlcl90eXBlIjoiYWRtaW4ifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
    /dashboard
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [10/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [5/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [1/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [4/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [8/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [6/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [3/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [2/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [9/10] /dashboard -> Status: 400, Size: 43 bytes
[info] [7/10] /dashboard -> Status: 400, Size: 43 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3747527531.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #10 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #5 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #1 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #4 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #8 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #6 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #3 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #2 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #9 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.

--- Request #7 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:08:07 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 10     /dashboard                                         400      43        
[info] 5      /dashboard                                         400      43        
[info] 1      /dashboard                                         400      43        
[info] 4      /dashboard                                         400      43        
[info] 8      /dashboard                                         400      43        
[info] 6      /dashboard                                         400      43        
[info] 3      /dashboard                                         400      43        
[info] 2      /dashboard                                         400      43        
[info] 9      /dashboard                                         400      43        
[info] 7      /dashboard                                         400      43        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
