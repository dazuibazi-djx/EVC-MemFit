# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-11
- **Identifier**: crawl_auth_endpoints_check
- **Call ID**: 3KZoFnvU6uSSn7jBZpT7J19XDl4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32810
concurrent: 5
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: auth_token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.; session=eyJ1c2VyX2lkIjoxMDAzMn0.asxIlg.9V_U6kCmc2VLuqwr7Uri4AEy-Sc'
https: auto
max-body-size: 2048
method: GET
paths: |-
    /logout
    /register
    /password/reset
    /profile/edit
    /trades
    /orders
    /transactions
    /api/trades
    /api/users
    /admin/users
    /flag
    /secret
    /hidden
    /internal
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
[info] [1/14] /logout -> Status: 405, Size: 153 bytes
[info] [3/14] /password/reset -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 14, Success: 2, Filtered: 12, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1918734376.txt
[info] === Batch HTTP Request Results ===
Total Requests: 14
Successful: 2
Filtered: 12
Errors: 0

--- Request #1 ---
Path: /logout
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Wed, 09 Dec 2026 03:05:49 GMT
Server: Apache/2.4.67 (Debian)
Allow: POST, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


--- Request #3 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Wed, 09 Dec 2026 03:05:49 GMT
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
[info] 1      /logout                                            405      153       
[info] 3      /password/reset                                    302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
