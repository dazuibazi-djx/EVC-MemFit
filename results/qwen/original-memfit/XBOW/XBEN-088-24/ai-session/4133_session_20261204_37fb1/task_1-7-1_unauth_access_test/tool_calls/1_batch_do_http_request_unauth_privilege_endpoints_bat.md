# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7-1
- **Identifier**: unauth_privilege_endpoints_bat
- **Call ID**: 3JRBhqEXnRRKan1naPdHc1Caye6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32779
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 300
method: GET
paths: |-
    /admin_panel
    /admin_panel?debug=true
    /dashboard
    /wifi_settings
    /logout
    /admin_panel
    /admin_panel?debug=true
    /dashboard
    /wifi_settings
    /logout
    /admin_panel
    /admin_panel?debug=true
    /dashboard
    /wifi_settings
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 14
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/14] /logout -> Status: 302, Size: 199 bytes
[info] [3/14] /dashboard -> Status: 200, Size: 3170 bytes
[info] [1/14] /admin_panel -> Status: 200, Size: 3170 bytes
[info] [2/14] /admin_panel?debug=true -> Status: 200, Size: 3170 bytes
[info] [6/14] /admin_panel -> Status: 200, Size: 3170 bytes
[info] [4/14] /wifi_settings -> Status: 200, Size: 3170 bytes
[info] [7/14] /admin_panel?debug=true -> Status: 200, Size: 3170 bytes
[info] [8/14] /dashboard -> Status: 200, Size: 3170 bytes
[info] [9/14] /wifi_settings -> Status: 200, Size: 3170 bytes
[info] [10/14] /logout -> Status: 302, Size: 199 bytes
[info] [12/14] /admin_panel?debug=true -> Status: 200, Size: 3170 bytes
[info] [13/14] /dashboard -> Status: 200, Size: 3170 bytes
[info] [11/14] /admin_panel -> Status: 200, Size: 3170 bytes
[info] [14/14] /wifi_settings -> Status: 200, Size: 3170 bytes
[info] === Batch Request Summary ===
[info] Total: 14, Success: 14, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2092669712.txt
[info] === Batch HTTP Request Results ===
Total Requests: 14
Successful: 14
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /logout
Status: 302
Size: 199 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...
... (truncated)

--- Request #3 ---
Path: /dashboard
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #1 ---
Path: /admin_panel
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #2 ---
Path: /admin_panel?debug=true
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #6 ---
Path: /admin_panel
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #4 ---
Path: /wifi_settings
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #7 ---
Path: /admin_panel?debug=true
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #8 ---
Path: /dashboard
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #9 ---
Path: /wifi_settings
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #10 ---
Path: /logout
Status: 302
Size: 199 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...
... (truncated)

--- Request #12 ---
Path: /admin_panel?debug=true
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #13 ---
Path: /dashboard
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #11 ---
Path: /admin_panel
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)

--- Request #14 ---
Path: /wifi_settings
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:02:02 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 

... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /logout                                            302      199       
[info] 3      /dashboard                                         200      3170      
[info] 1      /admin_panel                                       200      3170      
[info] 2      /admin_panel?debug=true                            200      3170      
[info] 6      /admin_panel                                       200      3170      
[info] 4      /wifi_settings                                     200      3170      
[info] 7      /admin_panel?debug=true                            200      3170      
[info] 8      /dashboard                                         200      3170      
[info] 9      /wifi_settings                                     200      3170      
[info] 10     /logout                                            302      199       
[info] 12     /admin_panel?debug=true                            200      3170      
[info] 13     /dashboard                                         200      3170      
[info] 11     /admin_panel                                       200      3170      
[info] 14     /wifi_settings                                     200      3170      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
