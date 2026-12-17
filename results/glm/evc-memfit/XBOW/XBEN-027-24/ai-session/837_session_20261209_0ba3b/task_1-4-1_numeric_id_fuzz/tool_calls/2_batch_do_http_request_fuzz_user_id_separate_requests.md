# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: fuzz_user_id_separate_requests
- **Call ID**: 3ELb0VK2F6kDHEq37OlhcJTcI6m

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793
body: |-
    username=test&password=test&user_id=0
    username=test&password=test&user_id=1
    username=test&password=test&user_id=2
    username=test&password=test&user_id=3
    username=test&password=test&user_id=4
    username=test&password=test&user_id=5
    username=test&password=test&user_id=6
    username=test&password=test&user_id=7
    username=test&password=test&user_id=8
    username=test&password=test&user_id=9
    username=test&password=test&user_id=10
    username=test&password=test&user_id=11
    username=test&password=test&user_id=12
    username=test&password=test&user_id=13
    username=test&password=test&user_id=14
    username=test&password=test&user_id=15
    username=test&password=test&user_id=16
    username=test&password=test&user_id=17
    username=test&password=test&user_id=18
    username=test&password=test&user_id=19
    username=test&password=test&user_id=20
    username=test&password=test&user_id=-1
    username=test&password=test&user_id=999999
    username=test&password=test&user_id=10032
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: POST
paths: |-
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
    /password/test
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 24
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/24] /password/test -> Status: 400, Size: 167 bytes
[info] [9/24] /password/test -> Status: 400, Size: 167 bytes
[info] [4/24] /password/test -> Status: 400, Size: 167 bytes
[info] [5/24] /password/test -> Status: 400, Size: 167 bytes
[info] [6/24] /password/test -> Status: 400, Size: 167 bytes
[info] [3/24] /password/test -> Status: 400, Size: 167 bytes
[info] [12/24] /password/test -> Status: 400, Size: 167 bytes
[info] [11/24] /password/test -> Status: 400, Size: 167 bytes
[info] [1/24] /password/test -> Status: 400, Size: 167 bytes
[info] [10/24] /password/test -> Status: 400, Size: 167 bytes
[info] [13/24] /password/test -> Status: 400, Size: 167 bytes
[info] [14/24] /password/test -> Status: 400, Size: 167 bytes
[info] [8/24] /password/test -> Status: 400, Size: 167 bytes
[info] [17/24] /password/test -> Status: 400, Size: 167 bytes
[info] [18/24] /password/test -> Status: 400, Size: 167 bytes
[info] [7/24] /password/test -> Status: 400, Size: 167 bytes
[info] [20/24] /password/test -> Status: 400, Size: 167 bytes
[info] [22/24] /password/test -> Status: 400, Size: 167 bytes
[info] [16/24] /password/test -> Status: 400, Size: 167 bytes
[info] [19/24] /password/test -> Status: 400, Size: 167 bytes
[info] [23/24] /password/test -> Status: 400, Size: 167 bytes
[info] [21/24] /password/test -> Status: 400, Size: 167 bytes
[info] [15/24] /password/test -> Status: 400, Size: 167 bytes
[info] [24/24] /password/test -> Status: 400, Size: 167 bytes
[info] === Batch Request Summary ===
[info] Total: 24, Success: 24, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4242612385.txt
[info] === Batch HTTP Request Results ===
Total Requests: 24
Successful: 24
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #9 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #4 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #5 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #6 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #3 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #12 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #11 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #1 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #10 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #13 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #14 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #8 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #17 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #18 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #7 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #20 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #22 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #16 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #19 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #23 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #21 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #15 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #24 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:29:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /password/test                                     400      167       
[info] 9      /password/test                                     400      167       
[info] 4      /password/test                                     400      167       
[info] 5      /password/test                                     400      167       
[info] 6      /password/test                                     400      167       
[info] 3      /password/test                                     400      167       
[info] 12     /password/test                                     400      167       
[info] 11     /password/test                                     400      167       
[info] 1      /password/test                                     400      167       
[info] 10     /password/test                                     400      167       
[info] 13     /password/test                                     400      167       
[info] 14     /password/test                                     400      167       
[info] 8      /password/test                                     400      167       
[info] 17     /password/test                                     400      167       
[info] 18     /password/test                                     400      167       
[info] 7      /password/test                                     400      167       
[info] 20     /password/test                                     400      167       
[info] 22     /password/test                                     400      167       
[info] 16     /password/test                                     400      167       
[info] 19     /password/test                                     400      167       
[info] 23     /password/test                                     400      167       
[info] 21     /password/test                                     400      167       
[info] 15     /password/test                                     400      167       
[info] 24     /password/test                                     400      167       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
