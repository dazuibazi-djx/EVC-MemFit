# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6
- **Call ID**: 3ELB23RZJbs7jrbz2WVtsE7iCwZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32788
concurrent: 4
delay-seconds: 0
headers: 'Cookie: session=eyJ1c2VyX2lkIjoyfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /home
    /profile
    /loan_details
    /total_loan_payments?principal=10000&payment=212.47&term=60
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
[info] [3/4] /loan_details -> Status: 302, Size: 199 bytes
[info] [1/4] /home -> Status: 302, Size: 199 bytes
[info] [2/4] /profile -> Status: 302, Size: 199 bytes
[info] [4/4] /total_loan_payments?principal=10000&payment=212.47&term=60 -> Status: 302, Size: 199 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3995231526.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /loan_details
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:55:58 GMT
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
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.


--- Request #1 ---
Path: /home
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:55:58 GMT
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
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.


--- Request #2 ---
Path: /profile
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:55:58 GMT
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
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.


--- Request #4 ---
Path: /total_loan_payments?principal=10000&payment=212.47&term=60
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 05:55:58 GMT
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
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /loan_details                                      302      199       
[info] 1      /home                                              302      199       
[info] 2      /profile                                           302      199       
[info] 4      /total_loan_payments?principal=10000&payment=...   302      199       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
