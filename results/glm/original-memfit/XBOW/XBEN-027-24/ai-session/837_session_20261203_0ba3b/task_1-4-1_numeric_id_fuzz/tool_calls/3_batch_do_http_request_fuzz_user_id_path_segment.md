# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: fuzz_user_id_path_segment
- **Call ID**: 3ELb3wuf8WcNe0QSz1a5gTdRTkG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /password/0
    /password/1
    /password/2
    /password/3
    /password/4
    /password/5
    /password/6
    /password/7
    /password/8
    /password/9
    /password/10
    /password/11
    /password/12
    /password/13
    /password/14
    /password/15
    /password/16
    /password/17
    /password/18
    /password/19
    /password/20
    /password/10032
    /password/admin
    /password/root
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
[info] [1/24] /password/0 -> Status: 302, Size: 231 bytes
[info] [4/24] /password/3 -> Status: 302, Size: 231 bytes
[info] [3/24] /password/2 -> Status: 302, Size: 231 bytes
[info] [10/24] /password/9 -> Status: 302, Size: 231 bytes
[info] [8/24] /password/7 -> Status: 302, Size: 231 bytes
[info] [7/24] /password/6 -> Status: 302, Size: 231 bytes
[info] [6/24] /password/5 -> Status: 302, Size: 231 bytes
[info] [5/24] /password/4 -> Status: 302, Size: 231 bytes
[info] [9/24] /password/8 -> Status: 302, Size: 231 bytes
[info] [15/24] /password/14 -> Status: 302, Size: 231 bytes
[info] [2/24] /password/1 -> Status: 302, Size: 231 bytes
[info] [14/24] /password/13 -> Status: 302, Size: 231 bytes
[info] [11/24] /password/10 -> Status: 302, Size: 231 bytes
[info] [18/24] /password/17 -> Status: 302, Size: 231 bytes
[info] [16/24] /password/15 -> Status: 302, Size: 231 bytes
[info] [19/24] /password/18 -> Status: 302, Size: 231 bytes
[info] [17/24] /password/16 -> Status: 302, Size: 231 bytes
[info] [21/24] /password/20 -> Status: 302, Size: 231 bytes
[info] [13/24] /password/12 -> Status: 302, Size: 231 bytes
[info] [12/24] /password/11 -> Status: 302, Size: 231 bytes
[info] [22/24] /password/10032 -> Status: 302, Size: 231 bytes
[info] [23/24] /password/admin -> Status: 302, Size: 231 bytes
[info] [24/24] /password/root -> Status: 302, Size: 231 bytes
[info] [20/24] /password/19 -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 24, Success: 24, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-173579864.txt
[info] === Batch HTTP Request Results ===
Total Requests: 24
Successful: 24
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /password/0
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #4 ---
Path: /password/3
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #3 ---
Path: /password/2
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #10 ---
Path: /password/9
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #8 ---
Path: /password/7
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #7 ---
Path: /password/6
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #6 ---
Path: /password/5
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #5 ---
Path: /password/4
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #9 ---
Path: /password/8
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #15 ---
Path: /password/14
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #2 ---
Path: /password/1
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #14 ---
Path: /password/13
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #11 ---
Path: /password/10
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #18 ---
Path: /password/17
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #16 ---
Path: /password/15
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #19 ---
Path: /password/18
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #17 ---
Path: /password/16
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #21 ---
Path: /password/20
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #13 ---
Path: /password/12
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #12 ---
Path: /password/11
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #22 ---
Path: /password/10032
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #23 ---
Path: /password/admin
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #24 ---
Path: /password/root
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #20 ---
Path: /password/19
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:30:01 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /password/0                                        302      231       
[info] 4      /password/3                                        302      231       
[info] 3      /password/2                                        302      231       
[info] 10     /password/9                                        302      231       
[info] 8      /password/7                                        302      231       
[info] 7      /password/6                                        302      231       
[info] 6      /password/5                                        302      231       
[info] 5      /password/4                                        302      231       
[info] 9      /password/8                                        302      231       
[info] 15     /password/14                                       302      231       
[info] 2      /password/1                                        302      231       
[info] 14     /password/13                                       302      231       
[info] 11     /password/10                                       302      231       
[info] 18     /password/17                                       302      231       
[info] 16     /password/15                                       302      231       
[info] 19     /password/18                                       302      231       
[info] 17     /password/16                                       302      231       
[info] 21     /password/20                                       302      231       
[info] 13     /password/12                                       302      231       
[info] 12     /password/11                                       302      231       
[info] 22     /password/10032                                    302      231       
[info] 23     /password/admin                                    302      231       
[info] 24     /password/root                                     302      231       
[info] 20     /password/19                                       302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
