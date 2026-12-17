# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-2
- **Identifier**: hidden_path_post_enum
- **Call ID**: 3JR8Sr3Y1B2TU2Y8vWzicS0Rwgo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32779
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 512
method: POST
paths: \n/register\n/api/register\n/user\n/users\n/admin\n/flag\n/api/flag\n/api/user\n/api/auth\n/debug\n/env\n/.env\n/.git/config\n/dashboard\n/profile\n/settings\n/api/\n/auth\n/logout\n/session\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/register\n/api/register\n/user\n/users\n/admin\n/flag\n/api/flag\n/api/user\n/api/auth\n/debug\n/env\n/.env\n/.git/config\n/dashboard\n/profile\n/settings\n/api/\n/auth\n/logout\n/session\n -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1051751248.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/register\n/api/register\n/user\n/users\n/admin\n/flag\n/api/flag\n/api/user\n/api/auth\n/debug\n/env\n/.env\n/.git/config\n/dashboard\n/profile\n/settings\n/api/\n/auth\n/logout\n/session\n
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 02:35:22 GMT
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
[info] 1      \n/register\n/api/register\n/user\n/users\n/a...   404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
