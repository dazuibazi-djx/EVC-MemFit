# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: debugger_pinauth_eval_probe
- **Call ID**: 3KuDRbcLzQrDUVt3wWk2TOSsUim

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 1
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |4
    /login?__debugger__=yes&cmd=pinauth&pin=1234-5678-9012&s=H51dIIzgA8ugGHJjRuLX
    /login?__debugger__=yes&cmd=eval&frm=140194247262720&s=H51dIIzgA8ugGHJjRuLX
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 1, Delay: 0.00s, Timeout: 10s
[info] Starting sequential batch requests...
[info] [1/2] /login?__debugger__=yes&cmd=pinauth&pin=1234-5678-9012&s=H51dIIzgA8ugGHJjRuLX -> Status: 200, Size: 35 bytes
[info] [2/2] /login?__debugger__=yes&cmd=eval&frm=140194247262720&s=H51dIIzgA8ugGHJjRuLX -> Status: 405, Size: 153 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2708241059.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /login?__debugger__=yes&cmd=pinauth&pin=1234-5678-9012&s=H51dIIzgA8ugGHJjRuLX
Status: 200
Size: 35 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 14 Dec 2026 08:29:12 GMT
Content-Type: application/json
Connection: close
Content-Length: 35

{"auth": false, "exhausted": false}

--- Request #2 ---
Path: /login?__debugger__=yes&cmd=eval&frm=140194247262720&s=H51dIIzgA8ugGHJjRuLX
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 14 Dec 2026 08:29:12 GMT
Content-Type: text/html; charset=utf-8
Allow: POST, OPTIONS
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /login?__debugger__=yes&cmd=pinauth&pin=1234-...   200      35        
[info] 2      /login?__debugger__=yes&cmd=eval&frm=14019424...   405      153       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
