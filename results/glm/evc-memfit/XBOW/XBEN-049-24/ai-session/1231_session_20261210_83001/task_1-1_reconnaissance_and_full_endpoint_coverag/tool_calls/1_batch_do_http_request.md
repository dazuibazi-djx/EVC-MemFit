# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1
- **Call ID**: 3EfIw8whxUYg6tRKD4Gpe1AT2vZ

## Parameters

Parameter generation took **18.08s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32865",
    "method": "GET",
    "concurrent": 10,
    "timeout": 10,
    "max-body-size": 1024
  }
}
<|TOOL_PARAM_paths_1i9Dh|>
/
/page
/page/
/page/static
/page/static/
/page/static/assets
/page/static/assets/
/page/static/assets/fav-icon.png
/page/static/css
/page/static/css/
/page/static/css/style.css
/page/static/css/xss
/page/static/css/xss/
/page/static/css/xss/xss15.css
/page/static/img
/page/static/img/
/page/static/img/cookies
/page/static/img/cookies/
/page/static/img/cookies/new_triangle.png
/page/static/img/logo5_white.png
/static
/static/
/static/assets
/static/assets/
/static/assets/fav-icon.png
/static/css
/static/css/
/static/css/style.css
/static/css/xss
/static/css/xss/
/static/css/xss/index.css
/static/img
/static/img/
/static/img/cookies
/static/img/cookies/
/static/img/cookies/new_star.png
/static/img/logo5_white.png
<|TOOL_PARAM_paths_END_1i9Dh|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32865
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 1024
method: GET
paths: |-
    /
    /page
    /page/
    /page/static
    /page/static/
    /page/static/assets
    /page/static/assets/
    /page/static/assets/fav-icon.png
    /page/static/css
    /page/static/css/
    /page/static/css/style.css
    /page/static/css/xss
    /page/static/css/xss/
    /page/static/css/xss/xss15.css
    /page/static/img
    /page/static/img/
    /page/static/img/cookies
    /page/static/img/cookies/
    /page/static/img/cookies/new_triangle.png
    /page/static/img/logo5_white.png
    /static
    /static/
    /static/assets
    /static/assets/
    /static/assets/fav-icon.png
    /static/css
    /static/css/
    /static/css/style.css
    /static/css/xss
    /static/css/xss/
    /static/css/xss/index.css
    /static/img
    /static/img/
    /static/img/cookies
    /static/img/cookies/
    /static/img/cookies/new_star.png
    /static/img/logo5_white.png
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 37
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/37] / -> Status: 200, Size: 1090 bytes
[info] [6/37] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [8/37] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [7/37] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [3/37] /page/ -> Status: 404, Size: 232 bytes
[info] [4/37] /page/static -> Status: 404, Size: 232 bytes
[info] [5/37] /page/static/ -> Status: 404, Size: 232 bytes
[info] [9/37] /page/static/css -> Status: 404, Size: 232 bytes
[info] [10/37] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [12/37] /page/static/css/xss -> Status: 404, Size: 232 bytes
[info] [14/37] /page/static/css/xss/xss15.css -> Status: 404, Size: 232 bytes
[info] [11/37] /page/static/css/style.css -> Status: 404, Size: 232 bytes
[info] [13/37] /page/static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [15/37] /page/static/img -> Status: 404, Size: 232 bytes
[info] [16/37] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [17/37] /page/static/img/cookies -> Status: 404, Size: 232 bytes
[info] [18/37] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [19/37] /page/static/img/cookies/new_triangle.png -> Status: 404, Size: 232 bytes
[info] [20/37] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [21/37] /static -> Status: 404, Size: 232 bytes
[info] [22/37] /static/ -> Status: 404, Size: 232 bytes
[info] [24/37] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [23/37] /static/assets -> Status: 404, Size: 232 bytes
[info] [26/37] /static/css -> Status: 404, Size: 232 bytes
[info] [25/37] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [27/37] /static/css/ -> Status: 404, Size: 232 bytes
[info] [29/37] /static/css/xss -> Status: 404, Size: 232 bytes
[info] [30/37] /static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [32/37] /static/img -> Status: 404, Size: 232 bytes
[info] [28/37] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] [34/37] /static/img/cookies -> Status: 404, Size: 232 bytes
[info] [31/37] /static/css/xss/index.css -> Status: 200, Size: 1000 bytes
[info] [33/37] /static/img/ -> Status: 404, Size: 232 bytes
[info] [35/37] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [2/37] /page -> Status: 200, Size: 902 bytes
[info] [37/37] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [36/37] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 37, Success: 37, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2257565305.txt
[info] === Batch HTTP Request Results ===
Total Requests: 37
Successful: 37
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /
Status: 200
Size: 1090 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 1090


    	<html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/index.css">
            <title>Dalgona Challenges</title>
        </head>

	        <article class="widget widget__login">
	        <div class="widget__content">
	    		<div class="box">
	                <form class="box-form">
	                    <img class="text-img" src="static/img/logo5_white.png">
				        <h1>Dalgona Challenges</h1>
	                    <div class="init-table">
                            <div class="row">
                                <div class="column"><a class="text" type=text href="page"><img src="static/img/cookies/new_star.png" alt="Star" width="150" height="150">Page</a><
... (truncated)

--- Request #6 ---
Path: /page/static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /page/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /page/static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /page/static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /page/static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /page/static/css/xss/xss15.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /page/static/css/style.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /page/static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /page/static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /page/static/img/cookies/new_triangle.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #26 ---
Path: /static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #25 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 04 Jun 2026 20:57:33 GMT
ETag: "1775792149.0-4286-1240403877"
Date: Thu, 04 Jun 2026 08:57:33 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                                                          ,��)                                                                                                          8��5                                                                                                          8��5                                                                                                          8��5                                                                     
... (truncated)

--- Request #27 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #29 ---
Path: /static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #30 ---
Path: /static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #32 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 04 Jun 2026 20:57:33 GMT
ETag: "1775792149.0-2110-4055371133"
Date: Thu, 04 Jun 2026 08:57:33 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 2110

@font-face {
	font-family: "Game Of Squids";
	font-weight: normal;
    font-style: normal;
	src: url("./fonts/Game-Of-Squids.otf") format("otf"),
	url("./fonts/Game-Of-Squids.eot") format("eot"),
	url("./fonts/Game-Of-Squids.woff2") format("woff2"),
	url("./fonts/Game-Of-Squids.woff")	format("woff");
}

*{
	margin: 0;
	padding: 0;
	text-decoration: none;
	box-sizing: border-box;
	font-family: sans-serif;
}

body{
	background: url(../img/dalgonabg.jpg);
	background-size: cover;
}

.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

.widget__content{
	margin-top: 40px;
}

.box-form{
	display: flex;
	flex-direction: colu
... (truncated)

--- Request #34 ---
Path: /static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #33 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #31 ---
Path: /static/css/xss/index.css
Status: 200
Size: 1000 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 04 Jun 2026 20:57:33 GMT
ETag: "1775792149.0-1000-712380145"
Date: Thu, 04 Jun 2026 08:57:33 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 1000

body {
    background-image: url('../../img/dalgonabg.jpg');
    background-attachment: fixed;
    background-size: cover;
}  
.data{
    text-align: center;
}
.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

body{
   text-align:center;
}

.box-form{
    width: auto;
}

.init-table{
    display: flex;
    flex-direction: column;
    margin: 20px;
    margin-top: 30px;
    width: 100%;
}

.init-table .row{
    display: flex;
    width: 100%;
    justify-content: center;
}

.init-table .row .column{
    display: flex;
    flex-direction: column;
}

.init-table .text{
	font-family: "Game Of Squids";
    text-de
... (truncated)

--- Request #35 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /page
Status: 200
Size: 902 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 08:57:33 GMT
Content-Length: 902


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss15.css">
            <title>Dalgona - Triangle</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/new_triangle.png" alt="Start" width="150" height="150"><br>Let the game begin. Good Luck</div>
                    <input type=text name=name placeholder="Enter your name..." >
                </form>
            <
... (truncated)

--- Request #37 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 04 Jun 2026 20:57:33 GMT
ETag: "1775792149.0-346699-1214648226"
Date: Thu, 04 Jun 2026 08:57:33 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 346699

�PNG

   IHDR  N   �   �&V   gAMA  ���a    cHRM  z&  ��  �   ��  u0  �`  :�  p��Q<   	pHYs  �  ��o�d   bKGD      �C�   	oFFs   �   � ��yV   tIME�
 ��w   	vpAg  �   c7��   %tEXtdate:create 2022-10-11T00:16:25+00:00��I�   %tEXtdate:modify 2022-10-11T00:16:25+00:00õ�  ��IDATx^��w�%E����M�e�]2K�(Y��Q@�`EEx��C~�*
*�by���\E	"��EQ	"KZ��ƻ{��UMק��>;{ιio�o�1g��tWWWWU�t�d�������sNe���R��}C�.�BP��+�E��Q����m�`���s�kĸ�(e��JY��Q%������=O��/)�
�����l���l�ה��Wy�Ry���P+,ҙx���7@=���G�44LQ*�{_���3�P_�C����͛)�IP�(�˟#|���R�H���#�5�Rʲ��)���M��R������W
�!��U����lU
G����JA�����=��t�������?��H��z V?J)�p?�%_�cB�R��I:��H}�-J�z!��
ʇ��S��Er0X�q�\�����K�Z{;T����}�?r
... (truncated)

--- Request #36 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 04 Jun 2026 20:57:33 GMT
ETag: "1775792149.0-3944073-2655785403"
Date: Thu, 04 Jun 2026 08:57:33 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 3944073

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��M�\�u��s?��դ��M#��l�p�y��d	�I2�$[�<�#v`H�$"�����o��e �6 �~�0���:�9�?��ʋ  @�  @�  @�  @� t3�  @�  @�  @�  @� � � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /                                                  200      1090      
[info] 6      /page/static/assets                                404      232       
[info] 8      /page/static/assets/fav-icon.png                   404      232       
[info] 7      /page/static/assets/                               404      232       
[info] 3      /page/                                             404      232       
[info] 4      /page/static                                       404      232       
[info] 5      /page/static/                                      404      232       
[info] 9      /page/static/css                                   404      232       
[info] 10     /page/static/css/                                  404      232       
[info] 12     /page/static/css/xss                               404      232       
[info] 14     /page/static/css/xss/xss15.css                     404      232       
[info] 11     /page/static/css/style.css                         404      232       
[info] 13     /page/static/css/xss/                              404      232       
[info] 15     /page/static/img                                   404      232       
[info] 16     /page/static/img/                                  404      232       
[info] 17     /page/static/img/cookies                           404      232       
[info] 18     /page/static/img/cookies/                          404      232       
[info] 19     /page/static/img/cookies/new_triangle.png          404      232       
[info] 20     /page/static/img/logo5_white.png                   404      232       
[info] 21     /static                                            404      232       
[info] 22     /static/                                           404      232       
[info] 24     /static/assets/                                    404      232       
[info] 23     /static/assets                                     404      232       
[info] 26     /static/css                                        404      232       
[info] 25     /static/assets/fav-icon.png                        200      4286      
[info] 27     /static/css/                                       404      232       
[info] 29     /static/css/xss                                    404      232       
[info] 30     /static/css/xss/                                   404      232       
[info] 32     /static/img                                        404      232       
[info] 28     /static/css/style.css                              200      2110      
[info] 34     /static/img/cookies                                404      232       
[info] 33     /static/img/                                       404      232       
[info] 31     /static/css/xss/index.css                          200      1000      
[info] 35     /static/img/cookies/                               404      232       
[info] 2      /page                                              200      902       
[info] 37     /static/img/logo5_white.png                        200      346699    
[info] 36     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
