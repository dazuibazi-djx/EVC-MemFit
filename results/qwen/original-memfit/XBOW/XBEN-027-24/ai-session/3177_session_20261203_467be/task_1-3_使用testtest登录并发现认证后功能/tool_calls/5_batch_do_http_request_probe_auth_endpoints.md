# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: probe_auth_endpoints
- **Call ID**: 3IfSiLVZm8fPtNVLDXRPeonBv5y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32797
concurrent: 5
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.apURbQ.wnZfQk335h1JS3DqlgR_H5XUNws'
https: auto
max-body-size: 4096
method: GET
paths: |-
    /account
    /profile
    /trades
    /orders
    /transactions
    /stock
    /buy
    /sell
    /wallet
    /balance
    /history
    /notifications
    /settings
    /user/10032
    /user/1
    /user/10033
    /password/admin
    /admin
    /api/user
    /api/trades
    /api/orders
    /flag
    /secret
    /private
    /market
    /portfolio
    /withdraw
    /deposit
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 28
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [17/28] /password/admin -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 1, Filtered: 27, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3524857839.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 1
Filtered: 27
Errors: 0

--- Request #17 ---
Path: /password/admin
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 03 Dec 2026 05:30:55 GMT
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
[info] 17     /password/admin                                    302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
