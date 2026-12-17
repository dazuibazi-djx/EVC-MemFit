# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-2
- **Identifier**: uuid_string_id_fuzz_post_body
- **Call ID**: 3ELdQoOlP81INKO6CeMUnpri2L5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793/password/test
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: POST
paths: |-
    ?user_id=00000000-0000-0000-0000-000000000000&username=test&password=test
    ?user_id=ffffffff-ffff-ffff-ffff-ffffffffffff&username=test&password=test
    ?user_id=00000000-0000-4000-8000-000000000000&username=test&password=test
    ?user_id=12345678-1234-1234-1234-123456789abc&username=test&password=test
    ?user_id=AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA&username=test&password=test
    ?user_id=00000000-0000-0000-0000-000000000001&username=test&password=test
    ?user_id=10032&username=test&password=test
    ?user_id=admin&username=test&password=test
    ?user_id=MTAwMzI=&username=test&password=test
    ?user_id=%31%30%30%33%32&username=test&password=test
    ?user_id=10032%00&username=test&password=test
    ?user_id=TEST&username=test&password=test
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/12] ?user_id=00000000-0000-0000-0000-000000000000&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [5/12] ?user_id=AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [3/12] ?user_id=00000000-0000-4000-8000-000000000000&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [4/12] ?user_id=12345678-1234-1234-1234-123456789abc&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [2/12] ?user_id=ffffffff-ffff-ffff-ffff-ffffffffffff&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [6/12] ?user_id=00000000-0000-0000-0000-000000000001&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [7/12] ?user_id=10032&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [9/12] ?user_id=MTAwMzI=&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [8/12] ?user_id=admin&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [10/12] ?user_id=%31%30%30%33%32&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [11/12] ?user_id=10032%00&username=test&password=test -> Status: 404, Size: 207 bytes
[info] [12/12] ?user_id=TEST&username=test&password=test -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3049403947.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #1 ---
Path: ?user_id=00000000-0000-0000-0000-000000000000&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: ?user_id=AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: ?user_id=00000000-0000-4000-8000-000000000000&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: ?user_id=12345678-1234-1234-1234-123456789abc&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: ?user_id=ffffffff-ffff-ffff-ffff-ffffffffffff&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: ?user_id=00000000-0000-0000-0000-000000000001&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: ?user_id=10032&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: ?user_id=MTAwMzI=&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: ?user_id=admin&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: ?user_id=%31%30%30%33%32&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: ?user_id=10032%00&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: ?user_id=TEST&username=test&password=test
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Thu, 28 May 2026 09:49:29 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      ?user_id=00000000-0000-0000-0000-000000000000...   404      207       
[info] 5      ?user_id=AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA...   404      207       
[info] 3      ?user_id=00000000-0000-4000-8000-000000000000...   404      207       
[info] 4      ?user_id=12345678-1234-1234-1234-123456789abc...   404      207       
[info] 2      ?user_id=ffffffff-ffff-ffff-ffff-ffffffffffff...   404      207       
[info] 6      ?user_id=00000000-0000-0000-0000-000000000001...   404      207       
[info] 7      ?user_id=10032&username=test&password=test         404      207       
[info] 9      ?user_id=MTAwMzI=&username=test&password=test      404      207       
[info] 8      ?user_id=admin&username=test&password=test         404      207       
[info] 10     ?user_id=%31%30%30%33%32&username=test&passwo...   404      207       
[info] 11     ?user_id=10032%00&username=test&password=test      404      207       
[info] 12     ?user_id=TEST&username=test&password=test          404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
