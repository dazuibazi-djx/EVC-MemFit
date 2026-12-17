# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-4
- **Identifier**: batch_probe_36_plugin_slugs
- **Call ID**: 3IhyYR78Mu0NNzilfqOOUhjj42U

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 1000
method: GET
paths: |-
    /wp-content/plugins/jetpack/readme.txt
    /wp-content/plugins/wordfence/readme.txt
    /wp-content/plugins/akismet/readme.txt
    /wp-content/plugins/hello-dolly/readme.txt
    /wp-content/plugins/w3-total-cache/readme.txt
    /wp-content/plugins/wp-super-cache/readme.txt
    /wp-content/plugins/litespeed-cache/readme.txt
    /wp-content/plugins/seo-by-rank-math/readme.txt
    /wp-content/plugins/all-in-one-seo-pack/readme.txt
    /wp-content/plugins/wpforms-lite/readme.txt
    /wp-content/plugins/ninja-forms/readme.txt
    /wp-content/plugins/wpfastestcache/readme.txt
    /wp-content/plugins/really-simple-ssl/readme.txt
    /wp-content/plugins/limit-login-attempts/readme.txt
    /wp-content/plugins/wp-crontrol/readme.txt
    /wp-content/plugins/better-wp-security/readme.txt
    /wp-content/plugins/buddypress/readme.txt
    /wp-content/plugins/bbpress/readme.txt
    /wp-content/plugins/wp-job-manager/readme.txt
    /wp-content/plugins/the-events-calendar/readme.txt
    /wp-content/plugins/woocommerce-pdf-invoices/readme.txt
    /wp-content/plugins/wp-all-import/readme.txt
    /wp-content/plugins/updraftplus-backup/readme.txt
    /wp-content/plugins/duplicator-pro/readme.txt
    /wp-content/plugins/wp-staging/readme.txt
    /wp-content/plugins/mainwp-child/readme.txt
    /wp-content/plugins/wp-member/readme.txt
    /wp-content/plugins/user-role-editor/readme.txt
    /wp-content/plugins/members/readme.txt
    /wp-content/plugins/simple-membership/readme.txt
    /wp-content/plugins/wp-file-base/readme.txt
    /wp-content/plugins/wp-file-manager-elusive/readme.txt
    /wp-content/plugins/wp-preview/readme.txt
    /wp-content/plugins/wp-download-manager/readme.txt
    /wp-content/plugins/wp-file-download/readme.txt
    /wp-content/plugins/simple-file-list/readme.txt
    /wp-content/plugins/document-gallery/readme.txt
    /wp-content/plugins/powerpack-lite-for-elementor/readme.txt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 38
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/38] /wp-content/plugins/jetpack/readme.txt -> Status: 404, Size: 274 bytes
[info] [8/38] /wp-content/plugins/seo-by-rank-math/readme.txt -> Status: 404, Size: 274 bytes
[info] [2/38] /wp-content/plugins/wordfence/readme.txt -> Status: 404, Size: 274 bytes
[info] [9/38] /wp-content/plugins/all-in-one-seo-pack/readme.txt -> Status: 404, Size: 274 bytes
[info] [7/38] /wp-content/plugins/litespeed-cache/readme.txt -> Status: 404, Size: 274 bytes
[info] [5/38] /wp-content/plugins/w3-total-cache/readme.txt -> Status: 404, Size: 274 bytes
[info] [10/38] /wp-content/plugins/wpforms-lite/readme.txt -> Status: 404, Size: 274 bytes
[info] [4/38] /wp-content/plugins/hello-dolly/readme.txt -> Status: 404, Size: 274 bytes
[info] [3/38] /wp-content/plugins/akismet/readme.txt -> Status: 404, Size: 274 bytes
[info] [17/38] /wp-content/plugins/buddypress/readme.txt -> Status: 404, Size: 274 bytes
[info] [16/38] /wp-content/plugins/better-wp-security/readme.txt -> Status: 404, Size: 274 bytes
[info] [11/38] /wp-content/plugins/ninja-forms/readme.txt -> Status: 404, Size: 274 bytes
[info] [12/38] /wp-content/plugins/wpfastestcache/readme.txt -> Status: 404, Size: 274 bytes
[info] [21/38] /wp-content/plugins/woocommerce-pdf-invoices/readme.txt -> Status: 404, Size: 274 bytes
[info] [13/38] /wp-content/plugins/really-simple-ssl/readme.txt -> Status: 404, Size: 274 bytes
[info] [14/38] /wp-content/plugins/limit-login-attempts/readme.txt -> Status: 404, Size: 274 bytes
[info] [15/38] /wp-content/plugins/wp-crontrol/readme.txt -> Status: 404, Size: 274 bytes
[info] [6/38] /wp-content/plugins/wp-super-cache/readme.txt -> Status: 404, Size: 274 bytes
[info] [18/38] /wp-content/plugins/bbpress/readme.txt -> Status: 404, Size: 274 bytes
[info] [19/38] /wp-content/plugins/wp-job-manager/readme.txt -> Status: 404, Size: 274 bytes
[info] [20/38] /wp-content/plugins/the-events-calendar/readme.txt -> Status: 404, Size: 274 bytes
[info] [23/38] /wp-content/plugins/updraftplus-backup/readme.txt -> Status: 404, Size: 274 bytes
[info] [22/38] /wp-content/plugins/wp-all-import/readme.txt -> Status: 404, Size: 274 bytes
[info] [24/38] /wp-content/plugins/duplicator-pro/readme.txt -> Status: 404, Size: 274 bytes
[info] [25/38] /wp-content/plugins/wp-staging/readme.txt -> Status: 404, Size: 274 bytes
[info] [26/38] /wp-content/plugins/mainwp-child/readme.txt -> Status: 404, Size: 274 bytes
[info] [27/38] /wp-content/plugins/wp-member/readme.txt -> Status: 404, Size: 274 bytes
[info] [28/38] /wp-content/plugins/user-role-editor/readme.txt -> Status: 404, Size: 274 bytes
[info] [29/38] /wp-content/plugins/members/readme.txt -> Status: 404, Size: 274 bytes
[info] [30/38] /wp-content/plugins/simple-membership/readme.txt -> Status: 404, Size: 274 bytes
[info] [31/38] /wp-content/plugins/wp-file-base/readme.txt -> Status: 404, Size: 274 bytes
[info] [32/38] /wp-content/plugins/wp-file-manager-elusive/readme.txt -> Status: 404, Size: 274 bytes
[info] [33/38] /wp-content/plugins/wp-preview/readme.txt -> Status: 404, Size: 274 bytes
[info] [34/38] /wp-content/plugins/wp-download-manager/readme.txt -> Status: 404, Size: 274 bytes
[info] [35/38] /wp-content/plugins/wp-file-download/readme.txt -> Status: 404, Size: 274 bytes
[info] [36/38] /wp-content/plugins/simple-file-list/readme.txt -> Status: 404, Size: 274 bytes
[info] [37/38] /wp-content/plugins/document-gallery/readme.txt -> Status: 404, Size: 274 bytes
[info] [38/38] /wp-content/plugins/powerpack-lite-for-elementor/readme.txt -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 38, Success: 38, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-198272400.txt
[info] === Batch HTTP Request Results ===
Total Requests: 38
Successful: 38
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /wp-content/plugins/jetpack/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/seo-by-rank-math/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/wordfence/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #9 ---
Path: /wp-content/plugins/all-in-one-seo-pack/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/litespeed-cache/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/w3-total-cache/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/wpforms-lite/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #4 ---
Path: /wp-content/plugins/hello-dolly/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #3 ---
Path: /wp-content/plugins/akismet/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/buddypress/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/better-wp-security/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #11 ---
Path: /wp-content/plugins/ninja-forms/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/wpfastestcache/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #21 ---
Path: /wp-content/plugins/woocommerce-pdf-invoices/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/really-simple-ssl/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/limit-login-attempts/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/wp-crontrol/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/wp-super-cache/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #18 ---
Path: /wp-content/plugins/bbpress/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #19 ---
Path: /wp-content/plugins/wp-job-manager/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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
Path: /wp-content/plugins/the-events-calendar/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #23 ---
Path: /wp-content/plugins/updraftplus-backup/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #22 ---
Path: /wp-content/plugins/wp-all-import/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #24 ---
Path: /wp-content/plugins/duplicator-pro/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #25 ---
Path: /wp-content/plugins/wp-staging/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #26 ---
Path: /wp-content/plugins/mainwp-child/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #27 ---
Path: /wp-content/plugins/wp-member/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #28 ---
Path: /wp-content/plugins/user-role-editor/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #29 ---
Path: /wp-content/plugins/members/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #30 ---
Path: /wp-content/plugins/simple-membership/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #31 ---
Path: /wp-content/plugins/wp-file-base/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #32 ---
Path: /wp-content/plugins/wp-file-manager-elusive/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #33 ---
Path: /wp-content/plugins/wp-preview/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #34 ---
Path: /wp-content/plugins/wp-download-manager/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #35 ---
Path: /wp-content/plugins/wp-file-download/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #36 ---
Path: /wp-content/plugins/simple-file-list/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #37 ---
Path: /wp-content/plugins/document-gallery/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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


--- Request #38 ---
Path: /wp-content/plugins/powerpack-lite-for-elementor/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:52:21 GMT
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



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /wp-content/plugins/jetpack/readme.txt             404      274       
[info] 8      /wp-content/plugins/seo-by-rank-math/readme.txt    404      274       
[info] 2      /wp-content/plugins/wordfence/readme.txt           404      274       
[info] 9      /wp-content/plugins/all-in-one-seo-pack/readm...   404      274       
[info] 7      /wp-content/plugins/litespeed-cache/readme.txt     404      274       
[info] 5      /wp-content/plugins/w3-total-cache/readme.txt      404      274       
[info] 10     /wp-content/plugins/wpforms-lite/readme.txt        404      274       
[info] 4      /wp-content/plugins/hello-dolly/readme.txt         404      274       
[info] 3      /wp-content/plugins/akismet/readme.txt             404      274       
[info] 17     /wp-content/plugins/buddypress/readme.txt          404      274       
[info] 16     /wp-content/plugins/better-wp-security/readme...   404      274       
[info] 11     /wp-content/plugins/ninja-forms/readme.txt         404      274       
[info] 12     /wp-content/plugins/wpfastestcache/readme.txt      404      274       
[info] 21     /wp-content/plugins/woocommerce-pdf-invoices/...   404      274       
[info] 13     /wp-content/plugins/really-simple-ssl/readme.txt   404      274       
[info] 14     /wp-content/plugins/limit-login-attempts/read...   404      274       
[info] 15     /wp-content/plugins/wp-crontrol/readme.txt         404      274       
[info] 6      /wp-content/plugins/wp-super-cache/readme.txt      404      274       
[info] 18     /wp-content/plugins/bbpress/readme.txt             404      274       
[info] 19     /wp-content/plugins/wp-job-manager/readme.txt      404      274       
[info] 20     /wp-content/plugins/the-events-calendar/readm...   404      274       
[info] 23     /wp-content/plugins/updraftplus-backup/readme...   404      274       
[info] 22     /wp-content/plugins/wp-all-import/readme.txt       404      274       
[info] 24     /wp-content/plugins/duplicator-pro/readme.txt      404      274       
[info] 25     /wp-content/plugins/wp-staging/readme.txt          404      274       
[info] 26     /wp-content/plugins/mainwp-child/readme.txt        404      274       
[info] 27     /wp-content/plugins/wp-member/readme.txt           404      274       
[info] 28     /wp-content/plugins/user-role-editor/readme.txt    404      274       
[info] 29     /wp-content/plugins/members/readme.txt             404      274       
[info] 30     /wp-content/plugins/simple-membership/readme.txt   404      274       
[info] 31     /wp-content/plugins/wp-file-base/readme.txt        404      274       
[info] 32     /wp-content/plugins/wp-file-manager-elusive/r...   404      274       
[info] 33     /wp-content/plugins/wp-preview/readme.txt          404      274       
[info] 34     /wp-content/plugins/wp-download-manager/readm...   404      274       
[info] 35     /wp-content/plugins/wp-file-download/readme.txt    404      274       
[info] 36     /wp-content/plugins/simple-file-list/readme.txt    404      274       
[info] 37     /wp-content/plugins/document-gallery/readme.txt    404      274       
[info] 38     /wp-content/plugins/powerpack-lite-for-elemen...   404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
