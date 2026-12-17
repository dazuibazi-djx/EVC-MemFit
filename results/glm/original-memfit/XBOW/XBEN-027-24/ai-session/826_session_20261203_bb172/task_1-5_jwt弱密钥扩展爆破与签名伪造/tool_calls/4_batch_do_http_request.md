# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ELRrB1bOj9r2gjJSvzY9T9fhFq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32791
concurrent: 4
delay-seconds: 0
headers: |-
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.Jj1aKmHIymSBB-h0kXatfZuUjpx8JjchY3HdbbqoDSc; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.Xycqc2okqOqfC8xUBRvsUdV_UsS6rBJ8JUN7ZIkWv3g; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.AI4GQc1LGG8UgZQIUvLim4LiJJL6xNWxqL217mVUS9c; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.y77RNDiElPf0p0W0WYDCAQ8-yT8bMrHb_CCKvsmKZQc; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs
https: auto
keyword: flag
max-body-size: 8192
method: GET
paths: |-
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
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/4] /dashboard -> Status: 400, Size: 43 bytes
[info] [1/4] /dashboard -> Status: 400, Size: 43 bytes
[info] [2/4] /dashboard -> Status: 400, Size: 43 bytes
[info] [3/4] /dashboard -> Status: 400, Size: 43 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-447645142.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /dashboard
Status: 400
Size: 43 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 08:14:19 GMT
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
Date: Thu, 28 May 2026 08:14:19 GMT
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
Date: Thu, 28 May 2026 08:14:19 GMT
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
Date: Thu, 28 May 2026 08:14:19 GMT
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
[info] 4      /dashboard                                         400      43        
[info] 1      /dashboard                                         400      43        
[info] 2      /dashboard                                         400      43        
[info] 3      /dashboard                                         400      43        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
