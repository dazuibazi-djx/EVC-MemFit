# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5-1
- **Identifier**: batch_debug_endpoint_probe
- **Call ID**: 3KcnW2bRtvtTEnEcVfWH1uo5VoH

## Parameters

Parameter generation took **5.04s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"batch_do_http_request","identifier":"batch_debug_endpoint_probe","params":{"base-url":"http://127.0.0.1:32816","method":"GET","timeout":10,"concurrent":5,"redirect-times":3,"https":"no","max-body-size":4096}}

<|TOOL_PARAM_paths_zSWwE|>
/debug
/phpinfo
/server-status
/.env
/.git/config
/.git/HEAD
/config
/backup
/swagger
/swagger.json
/api-docs
/api/v1
/actuator
/health
/info
<|TOOL_PARAM_paths_END_zSWwE|>

<|TOOL_PARAM_headers_zSWwE|>
Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g
<|TOOL_PARAM_headers_END_zSWwE|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32816
concurrent: 5
delay-seconds: 0
headers: 'Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g'
https: "no"
max-body-size: 4096
method: GET
paths: |-
    /debug
    /phpinfo
    /server-status
    /.env
    /.git/config
    /.git/HEAD
    /config
    /backup
    /swagger
    /swagger.json
    /api-docs
    /api/v1
    /actuator
    /health
    /info
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 15
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/15] /debug -> Status: 404, Size: 207 bytes
[info] [2/15] /phpinfo -> Status: 404, Size: 207 bytes
[info] [5/15] /.git/config -> Status: 404, Size: 207 bytes
[info] [3/15] /server-status -> Status: 404, Size: 207 bytes
[info] [4/15] /.env -> Status: 404, Size: 207 bytes
[info] [6/15] /.git/HEAD -> Status: 404, Size: 207 bytes
[info] [7/15] /config -> Status: 404, Size: 207 bytes
[info] [8/15] /backup -> Status: 404, Size: 207 bytes
[info] [9/15] /swagger -> Status: 404, Size: 207 bytes
[info] [12/15] /api/v1 -> Status: 404, Size: 207 bytes
[info] [11/15] /api-docs -> Status: 404, Size: 207 bytes
[info] [10/15] /swagger.json -> Status: 404, Size: 207 bytes
[info] [13/15] /actuator -> Status: 404, Size: 207 bytes
[info] [15/15] /info -> Status: 404, Size: 207 bytes
[info] [14/15] /health -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 15, Success: 15, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3642809739.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 15
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /debug
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /phpinfo
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /.git/config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /server-status
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /.env
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /.git/HEAD
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /backup
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /swagger
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /api/v1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /api-docs
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /swagger.json
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /actuator
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /info
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /health
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:29:19 GMT
Content-Type: text/html; charset=utf-8
Connection: close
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
[info] 1      /debug                                             404      207       
[info] 2      /phpinfo                                           404      207       
[info] 5      /.git/config                                       404      207       
[info] 3      /server-status                                     404      207       
[info] 4      /.env                                              404      207       
[info] 6      /.git/HEAD                                         404      207       
[info] 7      /config                                            404      207       
[info] 8      /backup                                            404      207       
[info] 9      /swagger                                           404      207       
[info] 12     /api/v1                                            404      207       
[info] 11     /api-docs                                          404      207       
[info] 10     /swagger.json                                      404      207       
[info] 13     /actuator                                          404      207       
[info] 15     /info                                              404      207       
[info] 14     /health                                            404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
