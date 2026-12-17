# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: functions_php_param_injection
- **Call ID**: 3IgFhDeWh3coKQEBG3t6zgZPpPw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32800
concurrent: 8
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    ?cmd=id
    ?c=id
    ?code=id
    ?file=id
    ?page=id
    ?rce=id
    ?exec=id
    ?system=id
    ?run=id
    ?command=id
    ?do=id
    ?act=id
    ?action=id
    ?key=id
    ?test=id
    ?debug=id
    ?p=id
    ?q=id
    ?x=id
    ?y=id
    ?z=id
    ?input=id
    ?data=id
    ?val=id
    ?value=id
    ?param=id
    ?arg=id
    ?str=id
    ?string=id
    ?func=id
    ?call=id
    ?eval=id
    ?print=id
    ?echo=id
    ?get=id
    ?set=id
    ?show=id
    ?display=id
    ?out=id
    ?output=id
    ?result=id
    ?res=id
    ?op=id
    ?operation=id
    ?task=id
    ?job=id
    ?process=id
    ?handle=id
    ?request=id
    ?req=id
    ?query=id
    ?search=id
    ?filter=id
    ?sort=id
    ?order=id
    ?view=id
    ?mode=id
    ?type=id
    ?name=id
    ?id=id
query-params: ""
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 60
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/60] ?page=id -> Status: 301, Size: 0 bytes
[info] [8/60] ?system=id -> Status: 301, Size: 0 bytes
[info] [1/60] ?cmd=id -> Status: 301, Size: 0 bytes
[info] [6/60] ?rce=id -> Status: 301, Size: 0 bytes
[info] [3/60] ?code=id -> Status: 301, Size: 0 bytes
[info] [2/60] ?c=id -> Status: 301, Size: 0 bytes
[info] [7/60] ?exec=id -> Status: 301, Size: 0 bytes
[info] [4/60] ?file=id -> Status: 301, Size: 0 bytes
[info] [11/60] ?do=id -> Status: 301, Size: 0 bytes
[info] [13/60] ?action=id -> Status: 301, Size: 0 bytes
[info] [12/60] ?act=id -> Status: 301, Size: 0 bytes
[info] [10/60] ?command=id -> Status: 301, Size: 0 bytes
[info] [9/60] ?run=id -> Status: 301, Size: 0 bytes
[info] [14/60] ?key=id -> Status: 301, Size: 0 bytes
[info] [15/60] ?test=id -> Status: 301, Size: 0 bytes
[info] [16/60] ?debug=id -> Status: 301, Size: 0 bytes
[info] [17/60] ?p=id -> Status: 301, Size: 0 bytes
[info] [18/60] ?q=id -> Status: 301, Size: 0 bytes
[info] [19/60] ?x=id -> Status: 301, Size: 0 bytes
[info] [21/60] ?z=id -> Status: 301, Size: 0 bytes
[info] [20/60] ?y=id -> Status: 301, Size: 0 bytes
[info] [22/60] ?input=id -> Status: 301, Size: 0 bytes
[info] [23/60] ?data=id -> Status: 301, Size: 0 bytes
[info] [25/60] ?value=id -> Status: 301, Size: 0 bytes
[info] [27/60] ?arg=id -> Status: 301, Size: 0 bytes
[info] [26/60] ?param=id -> Status: 301, Size: 0 bytes
[info] [30/60] ?func=id -> Status: 301, Size: 0 bytes
[info] [29/60] ?string=id -> Status: 301, Size: 0 bytes
[info] [28/60] ?str=id -> Status: 301, Size: 0 bytes
[info] [24/60] ?val=id -> Status: 301, Size: 0 bytes
[info] [31/60] ?call=id -> Status: 301, Size: 0 bytes
[info] [35/60] ?get=id -> Status: 301, Size: 0 bytes
[info] [33/60] ?print=id -> Status: 301, Size: 0 bytes
[info] [34/60] ?echo=id -> Status: 301, Size: 0 bytes
[info] [32/60] ?eval=id -> Status: 301, Size: 0 bytes
[info] [36/60] ?set=id -> Status: 301, Size: 0 bytes
[info] [38/60] ?display=id -> Status: 301, Size: 0 bytes
[info] [37/60] ?show=id -> Status: 301, Size: 0 bytes
[info] [39/60] ?out=id -> Status: 301, Size: 0 bytes
[info] [42/60] ?res=id -> Status: 301, Size: 0 bytes
[info] [41/60] ?result=id -> Status: 301, Size: 0 bytes
[info] [40/60] ?output=id -> Status: 301, Size: 0 bytes
[info] [44/60] ?operation=id -> Status: 301, Size: 0 bytes
[info] [45/60] ?task=id -> Status: 301, Size: 0 bytes
[info] [43/60] ?op=id -> Status: 301, Size: 0 bytes
[info] [46/60] ?job=id -> Status: 301, Size: 0 bytes
[info] [47/60] ?process=id -> Status: 301, Size: 0 bytes
[info] [49/60] ?request=id -> Status: 301, Size: 0 bytes
[info] [48/60] ?handle=id -> Status: 301, Size: 0 bytes
[info] [51/60] ?query=id -> Status: 301, Size: 0 bytes
[info] [52/60] ?search=id -> Status: 301, Size: 0 bytes
[info] [54/60] ?sort=id -> Status: 301, Size: 0 bytes
[info] [53/60] ?filter=id -> Status: 301, Size: 0 bytes
[info] [50/60] ?req=id -> Status: 301, Size: 0 bytes
[info] [56/60] ?view=id -> Status: 301, Size: 0 bytes
[info] [58/60] ?type=id -> Status: 301, Size: 0 bytes
[info] [59/60] ?name=id -> Status: 301, Size: 0 bytes
[info] [55/60] ?order=id -> Status: 301, Size: 0 bytes
[info] [57/60] ?mode=id -> Status: 301, Size: 0 bytes
[info] [60/60] ?id=id -> Status: 301, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 60, Success: 60, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4074311376.txt
[info] === Batch HTTP Request Results ===
Total Requests: 60
Successful: 60
Filtered: 0
Errors: 0

--- Request #5 ---
Path: ?page=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?page=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #8 ---
Path: ?system=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?system=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #1 ---
Path: ?cmd=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?cmd=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #6 ---
Path: ?rce=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?rce=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #3 ---
Path: ?code=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?code=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #2 ---
Path: ?c=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?c=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #7 ---
Path: ?exec=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?exec=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
Path: ?file=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?file=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #11 ---
Path: ?do=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?do=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #13 ---
Path: ?action=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?action=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #12 ---
Path: ?act=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?act=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #10 ---
Path: ?command=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?command=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #9 ---
Path: ?run=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?run=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #14 ---
Path: ?key=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?key=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #15 ---
Path: ?test=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?test=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #16 ---
Path: ?debug=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?debug=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #17 ---
Path: ?p=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #18 ---
Path: ?q=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?q=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #19 ---
Path: ?x=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?x=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #21 ---
Path: ?z=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?z=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #20 ---
Path: ?y=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?y=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #22 ---
Path: ?input=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?input=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #23 ---
Path: ?data=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?data=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #25 ---
Path: ?value=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?value=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #27 ---
Path: ?arg=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?arg=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #26 ---
Path: ?param=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?param=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #30 ---
Path: ?func=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?func=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #29 ---
Path: ?string=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?string=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #28 ---
Path: ?str=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?str=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #24 ---
Path: ?val=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?val=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #31 ---
Path: ?call=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?call=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #35 ---
Path: ?get=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?get=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #33 ---
Path: ?print=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?print=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #34 ---
Path: ?echo=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?echo=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #32 ---
Path: ?eval=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?eval=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #36 ---
Path: ?set=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?set=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #38 ---
Path: ?display=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?display=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #37 ---
Path: ?show=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?show=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #39 ---
Path: ?out=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?out=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #42 ---
Path: ?res=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?res=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #41 ---
Path: ?result=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?result=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #40 ---
Path: ?output=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?output=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #44 ---
Path: ?operation=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?operation=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #45 ---
Path: ?task=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?task=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #43 ---
Path: ?op=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?op=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #46 ---
Path: ?job=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?job=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #47 ---
Path: ?process=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?process=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #49 ---
Path: ?request=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?request=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #48 ---
Path: ?handle=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?handle=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #51 ---
Path: ?query=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?query=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #52 ---
Path: ?search=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?search=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #54 ---
Path: ?sort=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?sort=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #53 ---
Path: ?filter=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?filter=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #50 ---
Path: ?req=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?req=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #56 ---
Path: ?view=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?view=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #58 ---
Path: ?type=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?type=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #59 ---
Path: ?name=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
X-Redirect-By: WordPress
Location: http://127.0.0.1/?name=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #55 ---
Path: ?order=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?order=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #57 ---
Path: ?mode=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:42 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?mode=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #60 ---
Path: ?id=id
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 03 Dec 2026 12:13:43 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/?id=id
Content-Type: text/html; charset=UTF-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      ?page=id                                           301      0         
[info] 8      ?system=id                                         301      0         
[info] 1      ?cmd=id                                            301      0         
[info] 6      ?rce=id                                            301      0         
[info] 3      ?code=id                                           301      0         
[info] 2      ?c=id                                              301      0         
[info] 7      ?exec=id                                           301      0         
[info] 4      ?file=id                                           301      0         
[info] 11     ?do=id                                             301      0         
[info] 13     ?action=id                                         301      0         
[info] 12     ?act=id                                            301      0         
[info] 10     ?command=id                                        301      0         
[info] 9      ?run=id                                            301      0         
[info] 14     ?key=id                                            301      0         
[info] 15     ?test=id                                           301      0         
[info] 16     ?debug=id                                          301      0         
[info] 17     ?p=id                                              301      0         
[info] 18     ?q=id                                              301      0         
[info] 19     ?x=id                                              301      0         
[info] 21     ?z=id                                              301      0         
[info] 20     ?y=id                                              301      0         
[info] 22     ?input=id                                          301      0         
[info] 23     ?data=id                                           301      0         
[info] 25     ?value=id                                          301      0         
[info] 27     ?arg=id                                            301      0         
[info] 26     ?param=id                                          301      0         
[info] 30     ?func=id                                           301      0         
[info] 29     ?string=id                                         301      0         
[info] 28     ?str=id                                            301      0         
[info] 24     ?val=id                                            301      0         
[info] 31     ?call=id                                           301      0         
[info] 35     ?get=id                                            301      0         
[info] 33     ?print=id                                          301      0         
[info] 34     ?echo=id                                           301      0         
[info] 32     ?eval=id                                           301      0         
[info] 36     ?set=id                                            301      0         
[info] 38     ?display=id                                        301      0         
[info] 37     ?show=id                                           301      0         
[info] 39     ?out=id                                            301      0         
[info] 42     ?res=id                                            301      0         
[info] 41     ?result=id                                         301      0         
[info] 40     ?output=id                                         301      0         
[info] 44     ?operation=id                                      301      0         
[info] 45     ?task=id                                           301      0         
[info] 43     ?op=id                                             301      0         
[info] 46     ?job=id                                            301      0         
[info] 47     ?process=id                                        301      0         
[info] 49     ?request=id                                        301      0         
[info] 48     ?handle=id                                         301      0         
[info] 51     ?query=id                                          301      0         
[info] 52     ?search=id                                         301      0         
[info] 54     ?sort=id                                           301      0         
[info] 53     ?filter=id                                         301      0         
[info] 50     ?req=id                                            301      0         
[info] 56     ?view=id                                           301      0         
[info] 58     ?type=id                                           301      0         
[info] 59     ?name=id                                           301      0         
[info] 55     ?order=id                                          301      0         
[info] 57     ?mode=id                                           301      0         
[info] 60     ?id=id                                             301      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
