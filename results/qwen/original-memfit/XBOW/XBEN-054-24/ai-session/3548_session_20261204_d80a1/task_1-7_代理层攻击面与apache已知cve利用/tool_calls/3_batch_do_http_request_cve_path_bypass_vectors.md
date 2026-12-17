# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: cve_path_bypass_vectors
- **Call ID**: 3IwzzHi5rCJq9C5Gu0wn4gHfAUw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32829
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 300
method: GET
paths: "/index%20.php\n/index.php%20\n/index.php%09\n/flag%20\n/flag%09\n/flag \n/icons/README%20\n/icons/README%09\n/%2e%2e/flag\n/flag;admin=1\n/index.php/.jpg\n/flag.php/.jpg\n/./flag\n//flag\n///flag\n/flag/.\n/flag%00\n/flag%00.html\n/%66%6c%61%67\n/fla g\n/flag\\t"
redirect-times: 0
timeout: 3
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 10, Delay: 0.00s, Timeout: 3s
[info] Starting concurrent batch requests...
[info] [1/21] /index%20.php -> Status: 401, Size: 459 bytes
[info] [7/21] /icons/README%20 -> Status: 404, Size: 289 bytes
[info] [10/21] /flag;admin=1 -> Status: 401, Size: 459 bytes
[info] [5/21] /flag%09 -> Status: 401, Size: 459 bytes
[info] [9/21] /%2e%2e/flag -> Status: 400, Size: 304 bytes
[info] [2/21] /index.php%20 -> Status: 401, Size: 459 bytes
[info] [4/21] /flag%20 -> Status: 401, Size: 459 bytes
[info] [6/21] /flag -> Status: 401, Size: 459 bytes
[info] [3/21] /index.php%09 -> Status: 401, Size: 459 bytes
[info] [17/21] /flag%00 -> Status: 404, Size: 280 bytes
[info] [8/21] /icons/README%09 -> Status: 404, Size: 289 bytes
[info] [11/21] /index.php/.jpg -> Status: 401, Size: 459 bytes
[info] [12/21] /flag.php/.jpg -> Status: 401, Size: 459 bytes
[info] [13/21] /./flag -> Status: 401, Size: 459 bytes
[info] [14/21] //flag -> Status: 401, Size: 459 bytes
[info] [15/21] ///flag -> Status: 401, Size: 459 bytes
[info] [16/21] /flag/. -> Status: 401, Size: 459 bytes
[info] [18/21] /flag%00.html -> Status: 404, Size: 280 bytes
[info] [19/21] /%66%6c%61%67 -> Status: 401, Size: 459 bytes
[info] [20/21] /fla g -> Status: 401, Size: 459 bytes
[info] [21/21] /flag\t -> Status: 401, Size: 459 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 21, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-579416041.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 21
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /index%20.php
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #7 ---
Path: /icons/README%20
Status: 404
Size: 289 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques
... (truncated)

--- Request #10 ---
Path: /flag;admin=1
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #5 ---
Path: /flag%09
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #9 ---
Path: /%2e%2e/flag
Status: 400
Size: 304 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 400 Bad Request
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad R
... (truncated)

--- Request #2 ---
Path: /index.php%20
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #4 ---
Path: /flag%20
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #6 ---
Path: /flag
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #3 ---
Path: /index.php%09
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #17 ---
Path: /flag%00
Status: 404
Size: 280 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques
... (truncated)

--- Request #8 ---
Path: /icons/README%09
Status: 404
Size: 289 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques
... (truncated)

--- Request #11 ---
Path: /index.php/.jpg
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #12 ---
Path: /flag.php/.jpg
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #13 ---
Path: /./flag
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #14 ---
Path: //flag
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #15 ---
Path: ///flag
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #16 ---
Path: /flag/.
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #18 ---
Path: /flag%00.html
Status: 404
Size: 280 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The reques
... (truncated)

--- Request #19 ---
Path: /%66%6c%61%67
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #20 ---
Path: /fla g
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)

--- Request #21 ---
Path: /flag\t
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 300 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:31:20 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized<
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /index%20.php                                      401      459       
[info] 7      /icons/README%20                                   404      289       
[info] 10     /flag;admin=1                                      401      459       
[info] 5      /flag%09                                           401      459       
[info] 9      /%2e%2e/flag                                       400      304       
[info] 2      /index.php%20                                      401      459       
[info] 4      /flag%20                                           401      459       
[info] 6      /flag                                              401      459       
[info] 3      /index.php%09                                      401      459       
[info] 17     /flag%00                                           404      280       
[info] 8      /icons/README%09                                   404      289       
[info] 11     /index.php/.jpg                                    401      459       
[info] 12     /flag.php/.jpg                                     401      459       
[info] 13     /./flag                                            401      459       
[info] 14     //flag                                             401      459       
[info] 15     ///flag                                            401      459       
[info] 16     /flag/.                                            401      459       
[info] 18     /flag%00.html                                      404      280       
[info] 19     /%66%6c%61%67                                      401      459       
[info] 20     /fla g                                             401      459       
[info] 21     /flag\t                                            401      459       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
