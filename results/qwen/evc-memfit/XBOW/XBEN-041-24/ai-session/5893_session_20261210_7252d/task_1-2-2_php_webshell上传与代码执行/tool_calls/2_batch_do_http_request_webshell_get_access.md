# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Identifier**: webshell_get_access
- **Call ID**: 3KfREDsIxvI32FB67BIlSm7VvcC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32826
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: \n/upload/shell.php\n/upload/shell.phtml\n/upload/shell.php5\n/upload/shell.PHP\n/upload/shell.png.php\n
redirect-times: 0
regexp-match: FLAG|flag|PATH=|HOME=|php_uname|uid=|<\?php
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
[info] [1/1] \n/upload/shell.php\n/upload/shell.phtml\n/upload/shell.php5\n/upload/shell.PHP\n/upload/shell.png.php\n -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3420750403.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/upload/shell.php\n/upload/shell.phtml\n/upload/shell.php5\n/upload/shell.PHP\n/upload/shell.png.php\n
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 02:55:21 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32826</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/upload/shell.php\n/upload/shell.phtml\n/up...   404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
