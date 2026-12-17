# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-21
- **Identifier**: posts_direct_access_and_error_
- **Call ID**: 3IfzAHKbx1Zp4OAdT3i2sPCUOxA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: \n/posts/EternalBlue.php\n/posts/ScriptKiddie.php\n/posts/ScriptKiddie-v2.php\n/posts/Introduction-to-Machine-Learning.php\n/posts/The-Importance-of-Cybersecurity.php\n/posts/upload-article.php\n/include/navigation-bar.php\n/include/sidebar.php\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/posts/EternalBlue.php\n/posts/ScriptKiddie.php\n/posts/ScriptKiddie-v2.php\n/posts/Introduction-to-Machine-Learning.php\n/posts/The-Importance-of-Cybersecurity.php\n/posts/upload-article.php\n/include/navigation-bar.php\n/include/sidebar.php\n -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2920295472.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/posts/EternalBlue.php\n/posts/ScriptKiddie.php\n/posts/ScriptKiddie-v2.php\n/posts/Introduction-to-Machine-Learning.php\n/posts/The-Importance-of-Cybersecurity.php\n/posts/upload-article.php\n/include/navigation-bar.php\n/include/sidebar.php\n
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:57:46 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32798</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/posts/EternalBlue.php\n/posts/ScriptKiddie...   404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
