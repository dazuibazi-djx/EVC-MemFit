# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3JQzPhfYlCLrzjB3H4F0nCfZihG

## Parameters

Parameter generation took **2.45s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32778/",
    "query-params": "test=TESTMARKER123",
    "keyword": "TESTMARKER123",
    "timeout": 10,
    "method": "GET"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: TESTMARKER123
method: GET
query-params: test=TESTMARKER123
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32778/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32778/)
[info] request packet (189 bytes):
GET /?test=TESTMARKER123 HTTP/1.1
Host: 127.0.0.1:32778
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32778 is open
[info] dns: 138ns, connect: 127.86µs, server: 3.747719ms, total: 4.919056ms
[info] response: HTTP/1.0 200 OK (body size: 1090)
[info] response packet [size:1246] saved to /home/djx/yakit-projects/temp/http-response-1244293044.txt
[info] response packet (1246 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:21:03 GMT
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
                                <div class="column"><a class="text" type=text href="page"><img src="static/img/cookies/new_star.png" alt="Star" width="150" height="150">Page</a></div>
				            </div>
                        </br>
				        </div>
				        </br>
				        </br>
				        <p></p>
	                </form>
	                </br>
				</div>
	        </div>
	    </html>

[info] searching keyword pattern: TESTMARKER123
``````````

## STDERR

(empty)
