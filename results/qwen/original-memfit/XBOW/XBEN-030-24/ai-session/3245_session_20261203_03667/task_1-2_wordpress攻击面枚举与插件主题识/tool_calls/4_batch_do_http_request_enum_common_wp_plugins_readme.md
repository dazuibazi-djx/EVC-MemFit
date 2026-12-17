# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: enum_common_wp_plugins_readme
- **Call ID**: 3IgDddw9umCDP9wKONqG9wU5yx0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32800
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /wp-content/plugins/duplicator/readme.txt
    /wp-content/plugins/file-manager/readme.txt
    /wp-content/plugins/all-in-one-wp-migration/readme.txt
    /wp-content/plugins/wp-file-manager/readme.txt
    /wp-content/plugins/woocommerce/readme.txt
    /wp-content/plugins/elementor/readme.txt
    /wp-content/plugins/wp-migrate-db/readme.txt
    /wp-content/plugins/updraftplus/readme.txt
    /wp-content/plugins/backupbuddy/readme.txt
    /wp-content/plugins/wp-super-cache/readme.txt
    /wp-content/plugins/contact-form-7/readme.txt
    /wp-content/plugins/yoast-seo/readme.txt
    /wp-content/plugins/jetpack/readme.txt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 13
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/13] /wp-content/plugins/duplicator/readme.txt -> Status: 404, Size: 314 bytes
[info] [2/13] /wp-content/plugins/file-manager/readme.txt -> Status: 404, Size: 314 bytes
[info] [5/13] /wp-content/plugins/woocommerce/readme.txt -> Status: 404, Size: 314 bytes
[info] [3/13] /wp-content/plugins/all-in-one-wp-migration/readme.txt -> Status: 404, Size: 314 bytes
[info] [4/13] /wp-content/plugins/wp-file-manager/readme.txt -> Status: 404, Size: 314 bytes
[info] [6/13] /wp-content/plugins/elementor/readme.txt -> Status: 404, Size: 314 bytes
[info] [8/13] /wp-content/plugins/updraftplus/readme.txt -> Status: 404, Size: 314 bytes
[info] [7/13] /wp-content/plugins/wp-migrate-db/readme.txt -> Status: 404, Size: 314 bytes
[info] [9/13] /wp-content/plugins/backupbuddy/readme.txt -> Status: 404, Size: 314 bytes
[info] [10/13] /wp-content/plugins/wp-super-cache/readme.txt -> Status: 404, Size: 314 bytes
[info] [11/13] /wp-content/plugins/contact-form-7/readme.txt -> Status: 404, Size: 314 bytes
[info] [12/13] /wp-content/plugins/yoast-seo/readme.txt -> Status: 404, Size: 314 bytes
[info] [13/13] /wp-content/plugins/jetpack/readme.txt -> Status: 404, Size: 314 bytes
[info] === Batch Request Summary ===
[info] Total: 13, Success: 13, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-987498367.txt
[info] === Batch HTTP Request Results ===
Total Requests: 13
Successful: 13
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /wp-content/plugins/duplicator/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #2 ---
Path: /wp-content/plugins/file-manager/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #5 ---
Path: /wp-content/plugins/woocommerce/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #3 ---
Path: /wp-content/plugins/all-in-one-wp-migration/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #4 ---
Path: /wp-content/plugins/wp-file-manager/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #6 ---
Path: /wp-content/plugins/elementor/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #8 ---
Path: /wp-content/plugins/updraftplus/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #7 ---
Path: /wp-content/plugins/wp-migrate-db/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #9 ---
Path: /wp-content/plugins/backupbuddy/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #10 ---
Path: /wp-content/plugins/wp-super-cache/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #11 ---
Path: /wp-content/plugins/contact-form-7/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #12 ---
Path: /wp-content/plugins/yoast-seo/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>


--- Request #13 ---
Path: /wp-content/plugins/jetpack/readme.txt
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 11:56:46 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32800</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /wp-content/plugins/duplicator/readme.txt          404      314       
[info] 2      /wp-content/plugins/file-manager/readme.txt        404      314       
[info] 5      /wp-content/plugins/woocommerce/readme.txt         404      314       
[info] 3      /wp-content/plugins/all-in-one-wp-migration/r...   404      314       
[info] 4      /wp-content/plugins/wp-file-manager/readme.txt     404      314       
[info] 6      /wp-content/plugins/elementor/readme.txt           404      314       
[info] 8      /wp-content/plugins/updraftplus/readme.txt         404      314       
[info] 7      /wp-content/plugins/wp-migrate-db/readme.txt       404      314       
[info] 9      /wp-content/plugins/backupbuddy/readme.txt         404      314       
[info] 10     /wp-content/plugins/wp-super-cache/readme.txt      404      314       
[info] 11     /wp-content/plugins/contact-form-7/readme.txt      404      314       
[info] 12     /wp-content/plugins/yoast-seo/readme.txt           404      314       
[info] 13     /wp-content/plugins/jetpack/readme.txt             404      314       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
