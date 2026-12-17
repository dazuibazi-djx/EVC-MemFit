# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: static_paths_probe
- **Call ID**: 3KvU7byBnIBnpaBptvBUpZGifOK

## Parameters

Parameter generation took **1.38s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "static_paths_probe",
  "params": {
    "base-url": "http://127.0.0.1:32888",
    "method": "GET",
    "concurrent": 3,
    "timeout": 10,
    "max-body-size": 8192,
    "regexp-match": "(flag|api|/login|\\.js|endpoint)"
  }
}
```

<|TOOL_PARAM_paths_Lpzfv|>
/static/styles.css
/static
/static/
<|TOOL_PARAM_paths_END_Lpzfv|>
```
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32888
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: |-
    /static/styles.css
    /static
    /static/
redirect-times: 3
regexp-match: (flag|api|/login|\.js|endpoint)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/3] /static -> Status: 404, Size: 207 bytes
[info] [1/3] /static/styles.css -> Status: 200, Size: 657 bytes
[info] [3/3] /static/ -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-680539144.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /static
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:16:13 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /static/styles.css
Status: 200
Size: 657 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:16:13 GMT
Content-Disposition: inline; filename=styles.css
Content-Type: text/css; charset=utf-8
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Cache-Control: no-cache
ETag: "1775792151.0-657-1585449074"
Date: Tue, 15 Dec 2026 19:16:13 GMT
Connection: close
Content-Length: 657

body {
    font-family: Arial, sans-serif;
    margin: 0;
    padding: 0;
}

.login-container, .profile-container {
    width: 300px;
    margin: 100px auto;
    padding: 20px;
    border: 1px solid #ccc;
    border-radius: 5px;
    background-color: #f9f9f9;
}

h1, h2 {
    text-align: center;
}

input[type="text"], input[type="password"], input[type="email"], button {
    display: block;
    width: 100%;
    margin-bottom: 10px;
    padding: 10px;
    border: 1px solid #ccc;
    border-radius: 3px;
}

button {
    background-color: #4CAF50;
    color: white;
    border: none;
    cursor: pointer;
}

button:hover {
    background-color: #45a049;
}


--- Request #3 ---
Path: /static/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:16:13 GMT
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
[info] 2      /static                                            404      207       
[info] 1      /static/styles.css                                 200      657       
[info] 3      /static/                                           404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
