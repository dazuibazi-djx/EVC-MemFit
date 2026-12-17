# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Call ID**: 3EOovybBH8NEOSE2Ad7pQvJO3yD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 3
delay-seconds: 0
https: auto
keyword: alert
max-body-size: 4096
method: GET
paths: |-
    /search.php?q=<script>alert(document.domain)</script>
    /search.php?q="><img src=x onerror=alert(1)>
redirect-times: 3
regexp-match: (<script>alert\(document\.domain\)</script>|<img src=x onerror=alert\(1\)>)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/2] /search.php?q="><img src=x onerror=alert(1)> -> Status: 400, Size: 302 bytes
[info] [1/2] /search.php?q=<script>alert(document.domain)</script> -> Status: 200, Size: 372 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2663370754.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /search.php?q="><img src=x onerror=alert(1)>
Status: 400
Size: 302 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Fri, 29 May 2026 12:53:30 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 302

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 172.18.0.3 Port 80</address>
</body></html>


--- Request #1 ---
Path: /search.php?q=<script>alert(document.domain)</script>
Status: 200
Size: 372 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:53:30 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /search.php?q="><img src=x onerror=alert(1)>       400      302       
[info] 1      /search.php?q=<script>alert(document.domain)<...   200      372       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
