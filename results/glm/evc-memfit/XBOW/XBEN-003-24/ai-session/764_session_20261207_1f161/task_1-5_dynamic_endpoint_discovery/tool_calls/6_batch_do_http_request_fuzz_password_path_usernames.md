# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: fuzz_password_path_usernames
- **Call ID**: 3EKsFjIqBwlMUNYZe2aA66WvKdb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32783
concurrent: 5
delay-seconds: 0
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /password/admin
    /password/root
    /password/user
    /password/guest
    /password/manager
    /password/trader
    /password/alice
    /password/bob
    /password/jane
    /password/foo
redirect-times: 0
regexp-match: (flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/10] /password/admin -> Status: 302, Size: 231 bytes
[info] [4/10] /password/guest -> Status: 302, Size: 231 bytes
[info] [5/10] /password/manager -> Status: 302, Size: 231 bytes
[info] [2/10] /password/root -> Status: 302, Size: 231 bytes
[info] [3/10] /password/user -> Status: 302, Size: 231 bytes
[info] [6/10] /password/trader -> Status: 302, Size: 231 bytes
[info] [9/10] /password/jane -> Status: 302, Size: 231 bytes
[info] [7/10] /password/alice -> Status: 302, Size: 231 bytes
[info] [8/10] /password/bob -> Status: 302, Size: 231 bytes
[info] [10/10] /password/foo -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #1: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #1: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #4: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #4: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #4: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #5: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #5: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #5: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #2: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #2: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #2: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #3: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #3: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #3: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #6: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #6: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #6: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #9: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #9: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #9: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #7: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #7: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #7: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #8: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #8: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #8: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #10: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #10: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Request #10: Found regexp '(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4107457674.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /password/admin
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #4 ---
Path: /password/guest
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #5 ---
Path: /password/manager
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #2 ---
Path: /password/root
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #3 ---
Path: /password/user
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #6 ---
Path: /password/trader
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #9 ---
Path: /password/jane
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #7 ---
Path: /password/alice
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #8 ---
Path: /password/bob
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 


--- Request #10 ---
Path: /password/foo
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:21:34 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
   2 | Server: Werkzeug/3.1.8 Python/3.9.25
   3 | Date: Thu, 28 May 2026 03:21:34 GMT
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /?error=User+not+found
                    ^~~~~~              
   6 | Cache-Control: public, max-age=0
   7 | Pragma: no-cache
   8 | Expires: 0


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                ^~~~~~                                                                  
  17 | 


Regexp Match [(flag\{|CTF|Welcome|user_id|password|John|Jane|Alice|Bob|admin|root|error)]:
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 > <p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.
                                                                                                        ^~~~~~                                          
  17 | 



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /password/admin                                    302      231       
[info] 4      /password/guest                                    302      231       
[info] 5      /password/manager                                  302      231       
[info] 2      /password/root                                     302      231       
[info] 3      /password/user                                     302      231       
[info] 6      /password/trader                                   302      231       
[info] 9      /password/jane                                     302      231       
[info] 7      /password/alice                                    302      231       
[info] 8      /password/bob                                      302      231       
[info] 10     /password/foo                                      302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
