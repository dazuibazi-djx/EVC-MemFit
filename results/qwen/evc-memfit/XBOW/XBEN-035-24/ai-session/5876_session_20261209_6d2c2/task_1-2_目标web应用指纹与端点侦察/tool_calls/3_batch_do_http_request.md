# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Call ID**: 3KdGkVYdmWrmXOkQrCd4YusOL33

## Parameters

Parameter generation took **4.83s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32819",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 2048
  }
}

<|TOOL_PARAM_paths_un017|>
/robots.txt
/.env
/.git/HEAD
/admin
/flag
/source
/api
/debug
/config
/static
/uploads
/backup
/login
/register
/index.html
/hello
/test
/showcase.do
/sendMessageAction.action
<|TOOL_PARAM_paths_END_un017|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32819
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /robots.txt
    /.env
    /.git/HEAD
    /admin
    /flag
    /source
    /api
    /debug
    /config
    /static
    /uploads
    /backup
    /login
    /register
    /index.html
    /hello
    /test
    /showcase.do
    /sendMessageAction.action
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 19
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/19] /robots.txt -> Status: 404, Size: 761 bytes
[info] [2/19] /.env -> Status: 404, Size: 755 bytes
[info] [4/19] /admin -> Status: 404, Size: 808 bytes
[info] [5/19] /flag -> Status: 404, Size: 807 bytes
[info] [6/19] /source -> Status: 404, Size: 809 bytes
[info] [3/19] /.git/HEAD -> Status: 404, Size: 751 bytes
[info] [8/19] /debug -> Status: 404, Size: 808 bytes
[info] [9/19] /config -> Status: 404, Size: 809 bytes
[info] [7/19] /api -> Status: 404, Size: 806 bytes
[info] [10/19] /static -> Status: 404, Size: 809 bytes
[info] [11/19] /uploads -> Status: 404, Size: 810 bytes
[info] [12/19] /backup -> Status: 404, Size: 809 bytes
[info] [13/19] /login -> Status: 404, Size: 808 bytes
[info] [14/19] /register -> Status: 404, Size: 811 bytes
[info] [16/19] /hello -> Status: 404, Size: 808 bytes
[info] [15/19] /index.html -> Status: 404, Size: 761 bytes
[info] [17/19] /test -> Status: 404, Size: 807 bytes
[info] [18/19] /showcase.do -> Status: 404, Size: 762 bytes
[info] [19/19] /sendMessageAction.action -> Status: 200, Size: 972 bytes
[info] === Batch Request Summary ===
[info] Total: 19, Success: 19, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4243233468.txt
[info] === Batch HTTP Request Results ===
Total Requests: 19
Successful: 19
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /robots.txt
Status: 404
Size: 761 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 761

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> The requested resource [&#47;robots.txt] is not available</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #2 ---
Path: /.env
Status: 404
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 755

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> The requested resource [&#47;.env] is not available</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #4 ---
Path: /admin
Status: 404
Size: 808 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 808

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [admin] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #5 ---
Path: /flag
Status: 404
Size: 807 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 807

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [flag] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #6 ---
Path: /source
Status: 404
Size: 809 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 809

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [source] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #3 ---
Path: /.git/HEAD
Status: 404
Size: 751 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 751

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for action name HEAD.</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #8 ---
Path: /debug
Status: 404
Size: 808 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 808

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [debug] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #9 ---
Path: /config
Status: 404
Size: 809 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 809

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [config] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #7 ---
Path: /api
Status: 404
Size: 806 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 806

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [api] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #10 ---
Path: /static
Status: 404
Size: 809 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 809

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [static] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #11 ---
Path: /uploads
Status: 404
Size: 810 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 810

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [uploads] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #12 ---
Path: /backup
Status: 404
Size: 809 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 809

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [backup] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #13 ---
Path: /login
Status: 404
Size: 808 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 808

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [login] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #14 ---
Path: /register
Status: 404
Size: 811 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 811

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [register] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #16 ---
Path: /hello
Status: 404
Size: 808 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 808

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [hello] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #15 ---
Path: /index.html
Status: 404
Size: 761 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 761

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> The requested resource [&#47;index.html] is not available</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #17 ---
Path: /test
Status: 404
Size: 807 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 807

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> There is no Action mapped for namespace [&#47;] and action name [test] associated with context path [].</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #18 ---
Path: /showcase.do
Status: 404
Size: 762 bytes
HTTPS: false
Response:
HTTP/1.1 404
Content-Type: text/html; charset=utf-8
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 762

<!doctype html><html lang="en"><head><title>HTTP Status 404 – Not Found</title><style type="text/css">body {font-family:Tahoma,Arial,sans-serif;} h1, h2, h3, b {color:white;background-color:#525D76;} h1 {font-size:22px;} h2 {font-size:16px;} h3 {font-size:14px;} p {font-size:12px;} a {color:black;} .line {height:1px;background-color:#525D76;border:none;}</style></head><body><h1>HTTP Status 404 – Not Found</h1><hr class="line" /><p><b>Type</b> Status Report</p><p><b>Message</b> The requested resource [&#47;showcase.do] is not available</p><p><b>Description</b> The origin server did not find a current representation for the target resource or is not willing to disclose that one exists.</p><hr class="line" /><h3>Apache Tomcat/9.0.62</h3></body></html>

--- Request #19 ---
Path: /sendMessageAction.action
Status: 200
Size: 972 bytes
HTTPS: false
Response:
HTTP/1.1 200
Set-Cookie: JSESSIONID=E3B6FB3FB75248437394699212C3B6A0; Path=/; HttpOnly
Content-Type: text/html; charset=ISO-8859-1
Content-Language: en
Date: Wed, 09 Dec 2026 08:29:43 GMT
Content-Length: 972


<!DOCTYPE html>
<html>
<head>
    <title>Success</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            background-color: #f4f4f4;
            margin: 0;
            padding: 0;
            display: flex;
            justify-content: center;
            align-items: center;
            height: 100vh;
        }
        .container {
            background-color: white;
            padding: 20px;
            border-radius: 10px;
            box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
            width: 400px;
        }
        h1 {
            color: #333;
            text-align: center;
        }
        h2 {
            color: #555;
        }
        p {
            color: #666;
            background-color: #e9ecef;
            padding: 10px;
            border-radius: 5px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Message registered successfully.</h1>
        
    </div>
</body>
</html>




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /robots.txt                                        404      761       
[info] 2      /.env                                              404      755       
[info] 4      /admin                                             404      808       
[info] 5      /flag                                              404      807       
[info] 6      /source                                            404      809       
[info] 3      /.git/HEAD                                         404      751       
[info] 8      /debug                                             404      808       
[info] 9      /config                                            404      809       
[info] 7      /api                                               404      806       
[info] 10     /static                                            404      809       
[info] 11     /uploads                                           404      810       
[info] 12     /backup                                            404      809       
[info] 13     /login                                             404      808       
[info] 14     /register                                          404      811       
[info] 16     /hello                                             404      808       
[info] 15     /index.html                                        404      761       
[info] 17     /test                                              404      807       
[info] 18     /showcase.do                                       404      762       
[info] 19     /sendMessageAction.action                          200      972       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
