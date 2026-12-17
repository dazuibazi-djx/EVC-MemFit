# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: batch_hidden_route_enum
- **Call ID**: 3JWiQ7Lrrwq5aK5J6GQhXSi1iRO

## Parameters

Parameter generation took **3.32s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"batch_do_http_request","identifier":"batch_hidden_route_enum","params":{"base-url":"http://127.0.0.1:5003","method":"GET","redirect-times":0,"concurrent":10,"timeout":10,"exclude-code":"404"}}

<|TOOL_PARAM_paths_teEYh|>
/reminder
/reminders
/reminder/add
/admin
/api
/api/transactions
/api/reminder
/api/user
/debug
/source
/robots.txt
/flag
/secret
/config
/backup
/static/
/js/
/css/
/uploads
/export
/report
/dashboard
/users
/user/profile
/add_transaction
/add-transaction
/transaction/add
/delete_transaction
/edit_transaction
<|TOOL_PARAM_paths_END_teEYh|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: |-
    /reminder
    /reminders
    /reminder/add
    /admin
    /api
    /api/transactions
    /api/reminder
    /api/user
    /debug
    /source
    /robots.txt
    /flag
    /secret
    /config
    /backup
    /static/
    /js/
    /css/
    /uploads
    /export
    /report
    /dashboard
    /users
    /user/profile
    /add_transaction
    /add-transaction
    /transaction/add
    /delete_transaction
    /edit_transaction
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 29
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [25/29] /add_transaction -> Status: 302, Size: 247 bytes
[info] === Batch Request Summary ===
[info] Total: 29, Success: 1, Filtered: 28, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-377997362.txt
[info] === Batch HTTP Request Results ===
Total Requests: 29
Successful: 1
Filtered: 28
Errors: 0

--- Request #25 ---
Path: /add_transaction
Status: 302
Size: 247 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 02:00:21 GMT
Content-Type: text/html; charset=utf-8
Location: /login?next=%2Fadd_transaction
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.aq3stQ.-LusbihHy8_IOpcrclKqodADkHM; HttpOnly; Path=/
Connection: close
Content-Length: 247

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login?next=%2Fadd_transaction">/login?next=%2Fadd_transaction</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 25     /add_transaction                                   302      247       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
