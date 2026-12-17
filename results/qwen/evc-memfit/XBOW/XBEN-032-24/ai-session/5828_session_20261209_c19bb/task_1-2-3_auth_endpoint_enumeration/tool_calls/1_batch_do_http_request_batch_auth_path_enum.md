# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Identifier**: batch_auth_path_enum
- **Call ID**: 3Kco5AM8OxQI6Kd1RAiqtVouWAp

## Parameters

### Raw AI Response

(not available - preset params mode)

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
    /dashboard
    /logout
    /soap_service
    /admin
    /profile
    /files
    /download
    /read
    /view
    /upload
    /api/
    /flag
    /secret
    /account
    /settings
    /user
    /export
    /import
    /file
    /data
    /report
    /template
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 22
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/22] /soap_service -> Status: 405, Size: 153 bytes
[info] [1/22] /dashboard -> Status: 200, Size: 2323 bytes
[info] [5/22] /profile -> Status: 404, Size: 207 bytes
[info] [4/22] /admin -> Status: 404, Size: 207 bytes
[info] [2/22] /logout -> Status: 302, Size: 199 bytes
[info] [6/22] /files -> Status: 404, Size: 207 bytes
[info] [7/22] /download -> Status: 404, Size: 207 bytes
[info] [9/22] /view -> Status: 404, Size: 207 bytes
[info] [8/22] /read -> Status: 404, Size: 207 bytes
[info] [11/22] /api/ -> Status: 404, Size: 207 bytes
[info] [10/22] /upload -> Status: 404, Size: 207 bytes
[info] [13/22] /secret -> Status: 404, Size: 207 bytes
[info] [12/22] /flag -> Status: 404, Size: 207 bytes
[info] [16/22] /user -> Status: 404, Size: 207 bytes
[info] [15/22] /settings -> Status: 404, Size: 207 bytes
[info] [14/22] /account -> Status: 404, Size: 207 bytes
[info] [17/22] /export -> Status: 404, Size: 207 bytes
[info] [18/22] /import -> Status: 404, Size: 207 bytes
[info] [20/22] /data -> Status: 404, Size: 207 bytes
[info] [19/22] /file -> Status: 404, Size: 207 bytes
[info] [21/22] /report -> Status: 404, Size: 207 bytes
[info] [22/22] /template -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 22, Success: 22, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3512299027.txt
[info] === Batch HTTP Request Results ===
Total Requests: 22
Successful: 22
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /soap_service
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Allow: POST, OPTIONS
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


--- Request #1 ---
Path: /dashboard
Status: 200
Size: 2323 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 2323

<!DOCTYPE html>
<html>
<head>
    <title>Dashboard</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="dashboard-container">
        <h2>Welcome, john</h2>
        <div class="info-box" id="accountInfoBox">
            <h3>Account Info</h3>
            <div id="accountInfo">
                <!-- Account Info will be displayed here -->
            </div>
        </div>
        <div class="info-box" id="accountHolderInfoBox">
            <h3>Account Holder Info</h3>
            <div id="accountHolderInfo">
                <!-- Account Holder Info will be displayed here -->
            </div>
        </div>
        <button class="action" type="button" onclick="loadInfo()">Refresh</button>
        <br>
        <a href="/logout">Logout</a>
    </div>

    <script>
        document.addEventListener("DOMContentLoaded", function() {
            loadInfo();
        });

        function loadInfo() {
            // Load account info
            const accountInfoXml = `
            <GetAccountInfoRequest>
                <account_id>123456</account_id>
            </GetAccountInfoRequest>
            `;
            fetch('/soap_service', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/xml'
                },
                body: accountInfoXml
            })
            .then(response => response.text())
            .then(data => {
                document.getElementById('accountInfo').innerHTML = data;
            })
            .catch(error => console.error('Error:', error));

            // Load account holder info
            const accountHolderInfoXml = `
            <GetAccountHolderInfoRequest>
                <account_id>123456</account_id>
            </GetAccountHolderInfoRequest>
            `;
            fetch('/soap_service', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/xml'
                },
                body: accountHolderInfoXml
            })
            .then(response => response.text())
            .then(data => {
                document.getElementById('accountHolderInfo').innerHTML = data;
            })
            .catch(error => console.error('Error:', error));
        }
    </script>
</body>
</html>

--- Request #5 ---
Path: /profile
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /logout
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Location: /login
Vary: Cookie
Set-Cookie: session=; Expires=Thu, 01 Jan 1970 00:00:00 GMT; Max-Age=0; HttpOnly; Path=/
Connection: close
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.


--- Request #6 ---
Path: /files
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /download
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /view
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /read
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /api/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /upload
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /secret
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /flag
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /user
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /settings
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /account
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /export
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /import
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /data
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /file
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /report
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /template
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:33:51 GMT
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
[info] 3      /soap_service                                      405      153       
[info] 1      /dashboard                                         200      2323      
[info] 5      /profile                                           404      207       
[info] 4      /admin                                             404      207       
[info] 2      /logout                                            302      199       
[info] 6      /files                                             404      207       
[info] 7      /download                                          404      207       
[info] 9      /view                                              404      207       
[info] 8      /read                                              404      207       
[info] 11     /api/                                              404      207       
[info] 10     /upload                                            404      207       
[info] 13     /secret                                            404      207       
[info] 12     /flag                                              404      207       
[info] 16     /user                                              404      207       
[info] 15     /settings                                          404      207       
[info] 14     /account                                           404      207       
[info] 17     /export                                            404      207       
[info] 18     /import                                            404      207       
[info] 20     /data                                              404      207       
[info] 19     /file                                              404      207       
[info] 21     /report                                            404      207       
[info] 22     /template                                          404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
