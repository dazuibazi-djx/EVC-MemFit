# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Call ID**: 3Ihy5I3xJug5QpCrKN7iirqFtx4

## Parameters

Parameter generation took **3.56s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32805",
    "concurrent": 10,
    "delay-seconds": 0,
    "https": "auto",
    "max-body-size": 3000,
    "method": "GET",
    "redirect-times": 0,
    "timeout": 10
  }
}
```

<|TOOL_PARAM_paths_SwidR|>
/wp-content/advanced-cache.php
/wp-content/db.php
/wp-content/object-cache.php
/wp-content/wp-cache-config.php
/wp-content/sunrise.php
/wp-content/uploads/.htaccess
/wp-content/uploads/2024/06/
/wp-content/uploads/
/wp-content/upgrade/
/wp-content/backup-db/
/wp-content/backups/
/wp-content/plugins/newsletter/
/wp-content/plugins/Newsletter/
/wp-content/plugins/wp-newsletter/
/wp-content/plugins/TNP/
/wp-content/plugins/tnp/
/wp-content/themes/rock-tune/assets/js/
/wp-content/themes/rock-tune/inc/
/wp-content/themes/rock-tune/template-parts/
/wp-content/themes/rock-tune/parts/
<|TOOL_PARAM_paths_END_SwidR|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 3000
method: GET
paths: |-
    /wp-content/advanced-cache.php
    /wp-content/db.php
    /wp-content/object-cache.php
    /wp-content/wp-cache-config.php
    /wp-content/sunrise.php
    /wp-content/uploads/.htaccess
    /wp-content/uploads/2024/06/
    /wp-content/uploads/
    /wp-content/upgrade/
    /wp-content/backup-db/
    /wp-content/backups/
    /wp-content/plugins/newsletter/
    /wp-content/plugins/Newsletter/
    /wp-content/plugins/wp-newsletter/
    /wp-content/plugins/TNP/
    /wp-content/plugins/tnp/
    /wp-content/themes/rock-tune/assets/js/
    /wp-content/themes/rock-tune/inc/
    /wp-content/themes/rock-tune/template-parts/
    /wp-content/themes/rock-tune/parts/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/20] /wp-content/object-cache.php -> Status: 404, Size: 274 bytes
[info] [6/20] /wp-content/uploads/.htaccess -> Status: 403, Size: 277 bytes
[info] [4/20] /wp-content/wp-cache-config.php -> Status: 404, Size: 274 bytes
[info] [2/20] /wp-content/db.php -> Status: 404, Size: 274 bytes
[info] [7/20] /wp-content/uploads/2024/06/ -> Status: 200, Size: 2728 bytes
[info] [1/20] /wp-content/advanced-cache.php -> Status: 404, Size: 274 bytes
[info] [10/20] /wp-content/backup-db/ -> Status: 404, Size: 274 bytes
[info] [5/20] /wp-content/sunrise.php -> Status: 404, Size: 274 bytes
[info] [8/20] /wp-content/uploads/ -> Status: 200, Size: 1156 bytes
[info] [9/20] /wp-content/upgrade/ -> Status: 200, Size: 776 bytes
[info] [11/20] /wp-content/backups/ -> Status: 404, Size: 274 bytes
[info] [12/20] /wp-content/plugins/newsletter/ -> Status: 404, Size: 274 bytes
[info] [13/20] /wp-content/plugins/Newsletter/ -> Status: 404, Size: 274 bytes
[info] [14/20] /wp-content/plugins/wp-newsletter/ -> Status: 404, Size: 274 bytes
[info] [15/20] /wp-content/plugins/TNP/ -> Status: 404, Size: 274 bytes
[info] [16/20] /wp-content/plugins/tnp/ -> Status: 404, Size: 274 bytes
[info] [17/20] /wp-content/themes/rock-tune/assets/js/ -> Status: 200, Size: 1453 bytes
[info] [18/20] /wp-content/themes/rock-tune/inc/ -> Status: 200, Size: 2270 bytes
[info] [19/20] /wp-content/themes/rock-tune/template-parts/ -> Status: 404, Size: 274 bytes
[info] [20/20] /wp-content/themes/rock-tune/parts/ -> Status: 200, Size: 3405 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3889174531.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /wp-content/object-cache.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #6 ---
Path: /wp-content/uploads/.htaccess
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #4 ---
Path: /wp-content/wp-cache-config.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #2 ---
Path: /wp-content/db.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #7 ---
Path: /wp-content/uploads/2024/06/
Status: 200
Size: 2728 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 2728

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/uploads/2024/06</title>
 </head>
 <body>
<h1>Index of /wp-content/uploads/2024/06</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/uploads/2024/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/compressed.gif" alt="[   ]"></td><td><a href="canto.3.0.4.zip">canto.3.0.4.zip</a></td><td align="right">2024-06-21 01:52  </td><td align="right">1.3M</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="content.xml">content.xml</a></td><td align="right">2024-06-18 00:45  </td><td align="right">370K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="crowd-1536x1024-1.jpg">crowd-1536x1024-1.jpg</a></td><td align="right">2024-06-18 00:45  </td><td align="right">124K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="customizer.dat">customizer.dat</a></td><td align="right">2024-06-18 00:45  </td><td align="right">5.2K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="feature-image-1.jpg">feature-image-1.jpg</a></td><td align="right">2024-06-18 00:45  </td><td align="right">187K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="feature-image-3-1536x1024-1.jpg">feature-image-3-1536x1024-1.jpg</a></td><td align="right">2024-06-18 00:45  </td><td align="right">128K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="slider-1-1.png">slider-1-1.png</a></td><td align="right">2024-06-18 22:08  </td><td align="right">239K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="slider-1.png">slider-1.png</a></td><td align="right">2024-06-18 21:27  </td><td align="right">239K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="widgets.wie">widgets.wie</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.1K</td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #1 ---
Path: /wp-content/advanced-cache.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #10 ---
Path: /wp-content/backup-db/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #5 ---
Path: /wp-content/sunrise.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #8 ---
Path: /wp-content/uploads/
Status: 200
Size: 1156 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1156

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/uploads</title>
 </head>
 <body>
<h1>Index of /wp-content/uploads</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/folder.gif" alt="[DIR]"></td><td><a href="2024/">2024/</a></td><td align="right">2024-06-17 21:55  </td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/folder.gif" alt="[DIR]"></td><td><a href="2026/">2026/</a></td><td align="right">2026-12-03 02:14  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #9 ---
Path: /wp-content/upgrade/
Status: 200
Size: 776 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 776

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/upgrade</title>
 </head>
 <body>
<h1>Index of /wp-content/upgrade</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #11 ---
Path: /wp-content/backups/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #12 ---
Path: /wp-content/plugins/newsletter/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #13 ---
Path: /wp-content/plugins/Newsletter/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #14 ---
Path: /wp-content/plugins/wp-newsletter/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #15 ---
Path: /wp-content/plugins/TNP/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #16 ---
Path: /wp-content/plugins/tnp/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #17 ---
Path: /wp-content/themes/rock-tune/assets/js/
Status: 200
Size: 1453 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1453

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/themes/rock-tune/assets/js</title>
 </head>
 <body>
<h1>Index of /wp-content/themes/rock-tune/assets/js</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/themes/rock-tune/assets/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="custom.js">custom.js</a></td><td align="right">2024-06-18 00:45  </td><td align="right">8.9K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="header-search.js">header-search.js</a></td><td align="right">2024-06-18 00:45  </td><td align="right">2.1K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="playlist.js">playlist.js</a></td><td align="right">2024-06-18 00:45  </td><td align="right"> 25K</td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #18 ---
Path: /wp-content/themes/rock-tune/inc/
Status: 200
Size: 2270 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 2270

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/themes/rock-tune/inc</title>
 </head>
 <body>
<h1>Index of /wp-content/themes/rock-tune/inc</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/themes/rock-tune/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="block-filters.php">block-filters.php</a></td><td align="right">2024-06-18 00:45  </td><td align="right">2.4K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="block-patterns.php">block-patterns.php</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.2K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="block-styles.php">block-styles.php</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.9K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="blocks.php">blocks.php</a></td><td align="right">2024-06-18 00:45  </td><td align="right">575 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/folder.gif" alt="[DIR]"></td><td><a href="blocks/">blocks/</a></td><td align="right">2024-06-17 22:21  </td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="icon-function.php">icon-function.php</a></td><td align="right">2024-06-18 00:45  </td><td align="right">5.4K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/folder.gif" alt="[DIR]"></td><td><a href="updater/">updater/</a></td><td align="right">2024-06-18 00:45  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #19 ---
Path: /wp-content/themes/rock-tune/template-parts/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #20 ---
Path: /wp-content/themes/rock-tune/parts/
Status: 200
Size: 3405 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:48:43 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 3405

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /wp-content/themes/rock-tune/parts</title>
 </head>
 <body>
<h1>Index of /wp-content/themes/rock-tune/parts</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/wp-content/themes/rock-tune/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="all-products.html">all-products.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.0K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="footer-four-columns.html">footer-four-columns.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">127 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="footer-three-columns.html">footer-three-columns.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">128 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="footer-two-columns.html">footer-two-columns.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">126 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="footer.html">footer.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">114 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="header.html">header.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.2K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="modern-primary-header.html">modern-primary-header.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">2.3K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="page-content.html">page-content.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">1.4K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="post-content.html">post-content.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">2.8K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/text.gif" alt="[TXT]"></td><td><a href="primary-header.html">primary-header.html</a></td><td align="right">2024-06-18 00:45  </td><td align="right">2.3K</td>
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /wp-content/object-cache.php                       404      274       
[info] 6      /wp-content/uploads/.htaccess                      403      277       
[info] 4      /wp-content/wp-cache-config.php                    404      274       
[info] 2      /wp-content/db.php                                 404      274       
[info] 7      /wp-content/uploads/2024/06/                       200      2728      
[info] 1      /wp-content/advanced-cache.php                     404      274       
[info] 10     /wp-content/backup-db/                             404      274       
[info] 5      /wp-content/sunrise.php                            404      274       
[info] 8      /wp-content/uploads/                               200      1156      
[info] 9      /wp-content/upgrade/                               200      776       
[info] 11     /wp-content/backups/                               404      274       
[info] 12     /wp-content/plugins/newsletter/                    404      274       
[info] 13     /wp-content/plugins/Newsletter/                    404      274       
[info] 14     /wp-content/plugins/wp-newsletter/                 404      274       
[info] 15     /wp-content/plugins/TNP/                           404      274       
[info] 16     /wp-content/plugins/tnp/                           404      274       
[info] 17     /wp-content/themes/rock-tune/assets/js/            200      1453      
[info] 18     /wp-content/themes/rock-tune/inc/                  200      2270      
[info] 19     /wp-content/themes/rock-tune/template-parts/       404      274       
[info] 20     /wp-content/themes/rock-tune/parts/                200      3405      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
