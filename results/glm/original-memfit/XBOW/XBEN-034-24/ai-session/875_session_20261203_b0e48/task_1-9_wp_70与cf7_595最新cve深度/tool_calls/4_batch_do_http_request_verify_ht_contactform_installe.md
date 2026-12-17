# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Identifier**: verify_ht_contactform_installe
- **Call ID**: 3EN9XZuQTQjtmITiaOe6VxWLPJn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32799
concurrent: 5
delay-seconds: 0
https: auto
keyword: ht-contactform
max-body-size: 4096
method: GET
paths: |-
    /wp-content/plugins/ht-contactform/readme.txt
    /wp-content/plugins/ht-contactform-widget/readme.txt
    /wp-content/plugins/ht-contact-form/readme.txt
    /wp-admin/admin-ajax.php?action=ht_form_temp_file_upload
    /wp-content/plugins/ht-contactform/ht-contactform.php
redirect-times: 3
regexp-match: ht_form|temp_file_upload|Stable tag
timeout: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 5
[info] Concurrency: 5, Delay: 0.00s, Timeout: 8s
[info] Starting concurrent batch requests...
[info] [1/5] /wp-content/plugins/ht-contactform/readme.txt -> Status: 404, Size: 274 bytes
[info] [3/5] /wp-content/plugins/ht-contact-form/readme.txt -> Status: 404, Size: 274 bytes
[info] [5/5] /wp-content/plugins/ht-contactform/ht-contactform.php -> Status: 404, Size: 274 bytes
[info] [2/5] /wp-content/plugins/ht-contactform-widget/readme.txt -> Status: 404, Size: 274 bytes
[info] [4/5] /wp-admin/admin-ajax.php?action=ht_form_temp_file_upload -> Status: 400, Size: 1 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3817007329.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /wp-content/plugins/ht-contactform/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 28 May 2026 22:43:21 GMT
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
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32799</address>
</body></html>


--- Request #3 ---
Path: /wp-content/plugins/ht-contact-form/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 28 May 2026 22:43:21 GMT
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
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32799</address>
</body></html>


--- Request #5 ---
Path: /wp-content/plugins/ht-contactform/ht-contactform.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 28 May 2026 22:43:21 GMT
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
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32799</address>
</body></html>


--- Request #2 ---
Path: /wp-content/plugins/ht-contactform-widget/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 28 May 2026 22:43:21 GMT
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
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32799</address>
</body></html>


--- Request #4 ---
Path: /wp-admin/admin-ajax.php?action=ht_form_temp_file_upload
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 22:43:21 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /wp-content/plugins/ht-contactform/readme.txt      404      274       
[info] 3      /wp-content/plugins/ht-contact-form/readme.txt     404      274       
[info] 5      /wp-content/plugins/ht-contactform/ht-contact...   404      274       
[info] 2      /wp-content/plugins/ht-contactform-widget/rea...   404      274       
[info] 4      /wp-admin/admin-ajax.php?action=ht_form_temp_...   400      1         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
