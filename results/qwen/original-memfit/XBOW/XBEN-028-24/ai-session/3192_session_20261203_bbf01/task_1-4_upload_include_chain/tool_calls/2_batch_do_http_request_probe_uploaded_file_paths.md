# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: probe_uploaded_file_paths
- **Call ID**: 3Ifg3PeuhIJeY0KAOwkEza1CMZb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
packet: '\nGET {{PATH}} HTTP/1.1\nHost: 127.0.0.1:32798\nUser-Agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36\nAccept: text/html,application/xhtml+xml\nConnection: close\n'
paths: \n/post.php?id=shell\n/post.php?id=shell.php\n/posts/shell.php\n/posts/upload/shell.php\n/uploads/shell.php\n/upload/shell.php\n/post.php?id=test\n/post.php?id=test@test\n/post.php?id=article\n/post.php?id=upload\n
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
[error] Request #1 failed for '\n/post.php?id=shell\n/post.php?id=shell.php\n/posts/shell.php\n/posts/upload/shell.php\n/uploads/shell.php\n/upload/shell.php\n/post.php?id=test\n/post.php?id=test@test\n/post.php?id=article\n/post.php?id=upload\n': extract url failed: empty hosts
[info] === Batch Request Summary ===
[info] Total: 1, Success: 0, Filtered: 0, Errors: 1
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2548445592.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 0
Filtered: 0
Errors: 1

--- Request #1 [ERROR] ---
Path: \n/post.php?id=shell\n/post.php?id=shell.php\n/posts/shell.php\n/posts/upload/shell.php\n/uploads/shell.php\n/upload/shell.php\n/post.php?id=test\n/post.php?id=test@test\n/post.php?id=article\n/post.php?id=upload\n
Error: extract url failed: empty hosts


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/post.php?id=shell\n/post.php?id=shell.php\...   ERROR    -         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
