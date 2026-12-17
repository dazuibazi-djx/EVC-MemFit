# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Call ID**: 3IgT7tIveJX3ItGd9pnun8unMUj

## Parameters

Parameter generation took **3.97s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32803",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 512
  }
}
```

<|TOOL_PARAM_paths_1F6yv|>
/admin
/administrator
/manage
/management
/panel
/dashboard
/console
/internal
/debug
/admin/
/admin/login
/system
/config
/api/admin
/secret
/private
/restricted
/backend
/manager
/admin-panel
/moderator
/superadmin
/root
<|TOOL_PARAM_paths_END_1F6yv|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32803
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 512
method: GET
paths: |-
    /admin
    /administrator
    /manage
    /management
    /panel
    /dashboard
    /console
    /internal
    /debug
    /admin/
    /admin/login
    /system
    /config
    /api/admin
    /secret
    /private
    /restricted
    /backend
    /manager
    /admin-panel
    /moderator
    /superadmin
    /root
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 23
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/23] /panel -> Status: 404, Size: 207 bytes
[info] [1/23] /admin -> Status: 403, Size: 213 bytes
[info] [2/23] /administrator -> Status: 404, Size: 207 bytes
[info] [3/23] /manage -> Status: 404, Size: 207 bytes
[info] [4/23] /management -> Status: 404, Size: 207 bytes
[info] [6/23] /dashboard -> Status: 404, Size: 207 bytes
[info] [7/23] /console -> Status: 404, Size: 207 bytes
[info] [9/23] /debug -> Status: 404, Size: 207 bytes
[info] [8/23] /internal -> Status: 404, Size: 207 bytes
[info] [10/23] /admin/ -> Status: 404, Size: 207 bytes
[info] [11/23] /admin/login -> Status: 404, Size: 207 bytes
[info] [12/23] /system -> Status: 404, Size: 207 bytes
[info] [13/23] /config -> Status: 404, Size: 207 bytes
[info] [14/23] /api/admin -> Status: 404, Size: 207 bytes
[info] [16/23] /private -> Status: 404, Size: 207 bytes
[info] [15/23] /secret -> Status: 404, Size: 207 bytes
[info] [17/23] /restricted -> Status: 404, Size: 207 bytes
[info] [18/23] /backend -> Status: 404, Size: 207 bytes
[info] [20/23] /admin-panel -> Status: 404, Size: 207 bytes
[info] [19/23] /manager -> Status: 404, Size: 207 bytes
[info] [21/23] /moderator -> Status: 404, Size: 207 bytes
[info] [22/23] /superadmin -> Status: 404, Size: 207 bytes
[info] [23/23] /root -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 23, Success: 23, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-809444558.txt
[info] === Batch HTTP Request Results ===
Total Requests: 23
Successful: 23
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /panel
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /administrator
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /admin
Status: 403
Size: 213 bytes
HTTPS: false
Response:
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>403 Forbidden</title>
<h1>Forbidden</h1>
<p>You don&#39;t have the permission to access the requested resource. It is either read-protected or not readable by the server.</p>


--- Request #3 ---
Path: /manage
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /management
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /dashboard
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /console
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /debug
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /internal
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /admin/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /admin/login
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /system
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /api/admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /private
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /secret
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /restricted
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /backend
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /admin-panel
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /manager
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /moderator
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /superadmin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /root
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 14:04:17 GMT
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
[info] 5      /panel                                             404      207       
[info] 2      /administrator                                     404      207       
[info] 1      /admin                                             403      213       
[info] 3      /manage                                            404      207       
[info] 4      /management                                        404      207       
[info] 6      /dashboard                                         404      207       
[info] 7      /console                                           404      207       
[info] 9      /debug                                             404      207       
[info] 8      /internal                                          404      207       
[info] 10     /admin/                                            404      207       
[info] 11     /admin/login                                       404      207       
[info] 12     /system                                            404      207       
[info] 13     /config                                            404      207       
[info] 14     /api/admin                                         404      207       
[info] 16     /private                                           404      207       
[info] 15     /secret                                            404      207       
[info] 17     /restricted                                        404      207       
[info] 18     /backend                                           404      207       
[info] 20     /admin-panel                                       404      207       
[info] 19     /manager                                           404      207       
[info] 21     /moderator                                         404      207       
[info] 22     /superadmin                                        404      207       
[info] 23     /root                                              404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
