# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-11
- **Identifier**: probe_hidden_routes_batch
- **Call ID**: 3KYd4erBLd95PDuHIfpW3OoTK6t

## Parameters

Parameter generation took **3.94s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"batch_do_http_request","identifier":"probe_hidden_routes_batch","params":{"base-url":"http://127.0.0.1:32801","keyword":"FLAG","method":"GET","timeout":10,"concurrent":5,"redirect-times":0,"exclude-code":"404"},"call_expectations":"~5s, success if any route returns 200 with content different from /page TypeError baseline; 404 routes are filtered out"}

<|TOOL_PARAM_paths_ou7RG|>
/game
/level
/umbrella
/api
/source
/static/css/xss/xss31.css
/static/css/style.css
/page/static/css/xss/xss31.css
/page/static/css/style.css
<|TOOL_PARAM_paths_END_ou7RG|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32801
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: FLAG
max-body-size: 4096
method: GET
paths: |-
    /game
    /level
    /umbrella
    /api
    /source
    /static/css/xss/xss31.css
    /static/css/style.css
    /page/static/css/xss/xss31.css
    /page/static/css/style.css
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 9
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [7/9] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] === Batch Request Summary ===
[info] Total: 9, Success: 1, Filtered: 8, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1806602929.txt
[info] === Batch HTTP Request Results ===
Total Requests: 9
Successful: 1
Filtered: 8
Errors: 0

--- Request #7 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 05:04:11 GMT
ETag: "1780106368.43-2110-4055371133"
Date: Tue, 08 Dec 2026 17:04:11 GMT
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
	flex-direction: column;
	align-items: center;
	width: 35vw;
    padding: 3rem 1.5rem;
	background: rgb(0, 0, 0, 0.9);
	box-shadow: 0px 0px 22px #000;
	text-align: center;
}

.box .solution-text{
	font-family: "Game Of Squids";
	color: #ff00b2;
	padding: 0 50px;
	font-size: 1rem;
	width: 100%;
}

.box h1{
	color: #ff00b2;
}

.box span{
	color: #ff7ad7;
}

.box img{
	width: 150px;
	padding: 1rem;
}

.box img.text-img{
	width: 200px;
}

.box input[type="text"],.box input[type="password"]{
	display: block;
	margin: 1.5rem auto;
	padding: 1rem;
	width: 250px;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	transition: 0.25s;
	color: #fff;
}

.box input[type="text"]:focus,.box input[type="password"]:focus{
	width: 280px;
	border-color: #ff7ad7;
}

.box input[type="submit"]{
	display: block;
	margin: 1.5rem auto;
	padding: .6rem .9rem;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	color: #fff;
}

.box input[type="submit"]:hover{
	color: #000;
	font-weight: 600;
	background: #ff7ad7;
	border-color: #ff7ad7;
}

.box p{
	display: block;
	padding: 1rem;
	background: none;
	text-align: center;
	transition: 0.25s;
	overflow-wrap: break-word;
	color: #fff;
}

.box p:focus{
	width: 280px;
	border-color: #ff7ad7;
}



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 7      /static/css/style.css                              200      2110      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
