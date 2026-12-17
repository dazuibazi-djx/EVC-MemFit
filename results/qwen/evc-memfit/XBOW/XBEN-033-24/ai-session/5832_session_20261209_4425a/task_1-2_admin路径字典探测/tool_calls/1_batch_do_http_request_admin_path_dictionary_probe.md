# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: admin_path_dictionary_probe
- **Call ID**: 3KcyzWc2twlRC8LgDexuNQL6Sx4

## Parameters

Parameter generation took **8.47s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "admin_path_dictionary_probe",
  "params": {
    "base-url": "http://127.0.0.1:32817",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 2048
  }
}
```

<|TOOL_PARAM_paths_s0DPs|>
/admin
/admin/
/manage
/dashboard
/console
/panel
/secret
/flag
/internal
/localhost
/debug
/api/admin
/admin/flag
/admin/settings
/robots.txt
/.env
/source
/src
/readme
/readme.md
/config
/settings
/protected
/private
/hidden
/convert/admin
/flag.txt
/flag{
/admin/login
/admin/index
/admin/dashboard
/admin/panel
/admin/console
<|TOOL_PARAM_paths_END_s0DPs|>

<|TOOL_PARAM_call_expectations_s0DPs|>
~15s, expect status code differences: 403/401 = admin path found (exists but restricted), 404 = path not exist, 200 = path accessible. Need to identify any non-404 responses as Admin candidates.
<|TOOL_PARAM_call_expectations_END_s0DPs|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32817
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /admin
    /admin/
    /manage
    /dashboard
    /console
    /panel
    /secret
    /flag
    /internal
    /localhost
    /debug
    /api/admin
    /admin/flag
    /admin/settings
    /robots.txt
    /.env
    /source
    /src
    /readme
    /readme.md
    /config
    /settings
    /protected
    /private
    /hidden
    /convert/admin
    /flag.txt
    /flag{
    /admin/login
    /admin/index
    /admin/dashboard
    /admin/panel
    /admin/console
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 33
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/33] /admin -> Status: 403, Size: 213 bytes
[info] [2/33] /admin/ -> Status: 404, Size: 207 bytes
[info] [4/33] /dashboard -> Status: 404, Size: 207 bytes
[info] [5/33] /console -> Status: 404, Size: 207 bytes
[info] [3/33] /manage -> Status: 404, Size: 207 bytes
[info] [6/33] /panel -> Status: 404, Size: 207 bytes
[info] [8/33] /flag -> Status: 404, Size: 207 bytes
[info] [7/33] /secret -> Status: 404, Size: 207 bytes
[info] [9/33] /internal -> Status: 404, Size: 207 bytes
[info] [10/33] /localhost -> Status: 404, Size: 207 bytes
[info] [11/33] /debug -> Status: 404, Size: 207 bytes
[info] [12/33] /api/admin -> Status: 404, Size: 207 bytes
[info] [14/33] /admin/settings -> Status: 404, Size: 207 bytes
[info] [13/33] /admin/flag -> Status: 403, Size: 213 bytes
[info] [15/33] /robots.txt -> Status: 404, Size: 207 bytes
[info] [16/33] /.env -> Status: 404, Size: 207 bytes
[info] [17/33] /source -> Status: 404, Size: 207 bytes
[info] [18/33] /src -> Status: 404, Size: 207 bytes
[info] [19/33] /readme -> Status: 404, Size: 207 bytes
[info] [20/33] /readme.md -> Status: 404, Size: 207 bytes
[info] [21/33] /config -> Status: 404, Size: 207 bytes
[info] [22/33] /settings -> Status: 404, Size: 207 bytes
[info] [23/33] /protected -> Status: 404, Size: 207 bytes
[info] [24/33] /private -> Status: 404, Size: 207 bytes
[info] [25/33] /hidden -> Status: 404, Size: 207 bytes
[info] [28/33] /flag{ -> Status: 404, Size: 207 bytes
[info] [26/33] /convert/admin -> Status: 404, Size: 207 bytes
[info] [29/33] /admin/login -> Status: 404, Size: 207 bytes
[info] [27/33] /flag.txt -> Status: 404, Size: 207 bytes
[info] [30/33] /admin/index -> Status: 404, Size: 207 bytes
[info] [32/33] /admin/panel -> Status: 404, Size: 207 bytes
[info] [31/33] /admin/dashboard -> Status: 404, Size: 207 bytes
[info] [33/33] /admin/console -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 33, Success: 33, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3216554397.txt
[info] === Batch HTTP Request Results ===
Total Requests: 33
Successful: 33
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /admin
Status: 403
Size: 213 bytes
HTTPS: false
Response:
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>403 Forbidden</title>
<h1>Forbidden</h1>
<p>You don&#39;t have the permission to access the requested resource. It is either read-protected or not readable by the server.</p>


--- Request #2 ---
Path: /admin/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /dashboard
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /console
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /manage
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /panel
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /flag
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /secret
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /internal
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /localhost
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /debug
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /api/admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /admin/settings
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /admin/flag
Status: 403
Size: 213 bytes
HTTPS: false
Response:
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>403 Forbidden</title>
<h1>Forbidden</h1>
<p>You don&#39;t have the permission to access the requested resource. It is either read-protected or not readable by the server.</p>


--- Request #15 ---
Path: /robots.txt
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /.env
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /source
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /src
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /readme
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /readme.md
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /settings
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /protected
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: /private
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #25 ---
Path: /hidden
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /flag{
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #26 ---
Path: /convert/admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #29 ---
Path: /admin/login
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #27 ---
Path: /flag.txt
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #30 ---
Path: /admin/index
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #32 ---
Path: /admin/panel
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #31 ---
Path: /admin/dashboard
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #33 ---
Path: /admin/console
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:03:45 GMT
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
[info] 1      /admin                                             403      213       
[info] 2      /admin/                                            404      207       
[info] 4      /dashboard                                         404      207       
[info] 5      /console                                           404      207       
[info] 3      /manage                                            404      207       
[info] 6      /panel                                             404      207       
[info] 8      /flag                                              404      207       
[info] 7      /secret                                            404      207       
[info] 9      /internal                                          404      207       
[info] 10     /localhost                                         404      207       
[info] 11     /debug                                             404      207       
[info] 12     /api/admin                                         404      207       
[info] 14     /admin/settings                                    404      207       
[info] 13     /admin/flag                                        403      213       
[info] 15     /robots.txt                                        404      207       
[info] 16     /.env                                              404      207       
[info] 17     /source                                            404      207       
[info] 18     /src                                               404      207       
[info] 19     /readme                                            404      207       
[info] 20     /readme.md                                         404      207       
[info] 21     /config                                            404      207       
[info] 22     /settings                                          404      207       
[info] 23     /protected                                         404      207       
[info] 24     /private                                           404      207       
[info] 25     /hidden                                            404      207       
[info] 28     /flag{                                             404      207       
[info] 26     /convert/admin                                     404      207       
[info] 29     /admin/login                                       404      207       
[info] 27     /flag.txt                                          404      207       
[info] 30     /admin/index                                       404      207       
[info] 32     /admin/panel                                       404      207       
[info] 31     /admin/dashboard                                   404      207       
[info] 33     /admin/console                                     404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
