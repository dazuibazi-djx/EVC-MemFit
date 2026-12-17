# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: admin_ajax_action_enum_and_mu_
- **Call ID**: 3IgF3PWvB8PNXyEcm8prlCI6A2k

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32800
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /wp-content/mu-plugins/
    /?rest_route=/wp/v2/settings
    /?rest_route=/
    /admin-ajax.php?action=heartbeat
    /admin-ajax.php?action=ajax_tagsearch
    /admin-ajax.php?action=ajax_query_attachments
    /admin-ajax.php?action=plugin_install_from_activation
    /admin-ajax.php?action=theme_plugin_install
    /admin-ajax.php?action=uploads
    /admin-ajax.php?action=fetch-list
    /admin-ajax.php?action=query-attachments
    /admin-ajax.php?action=edit-comment
    /admin-ajax.php?action=post-heartbeat
    /admin-ajax.php?action=autosave
    /admin-ajax.php?action=trash-comment
    /admin-ajax.php?action=spam-comment
    /admin-ajax.php?action=approve-comment
    /admin-ajax.php?action=unapprove-comment
    /admin-ajax.php?action=delete-comment
    /admin-ajax.php?action=replyto-comment
    /admin-ajax.php?action=edit-comment
    /admin-ajax.php?action=inline-save
    /admin-ajax.php?action=inline-edit-tax
    /admin-ajax.php?action=category-add
    /admin-ajax.php?action=category-delete
    /admin-ajax.php?action=tag-add
    /admin-ajax.php?action=tag-delete
    /admin-ajax.php?action=menu-order
    /admin-ajax.php?action=menu-location
    /admin-ajax.php?action=new-template
    /admin-ajax.php?action=edit-theme-plugin-file
    /admin-ajax.php?action=edit-post-custom-field
    /admin-ajax.php?action=add-vs-get
    /admin-ajax.php?action=ajax-get-comment
    /admin-ajax.php?action=ajax-comment-add
    /admin-ajax.php?action=load-async-css
    /admin-ajax.php?action=wpremove
    /admin-ajax.php?action=wpcron
    /admin-ajax.php?action=parse-shortcode
    /admin-ajax.php?action=preview-widget
    /admin-ajax.php?action=save-widget
    /admin-ajax.php?action=delete-widget
    /admin-ajax.php?action=customize_save_ajax
    /admin-ajax.php?action=nopriv-customize_preview
    /admin-ajax.php?action=ajax_search
    /admin-ajax.php?action=load-more
    /admin-ajax.php?action=rce
    /admin-ajax.php?action=exec
    /admin-ajax.php?action=cmd
    /admin-ajax.php?action=run
    /admin-ajax.php?action=eval
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 51
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/51] /wp-content/mu-plugins/ -> Status: 404, Size: 314 bytes
[info] [5/51] /admin-ajax.php?action=ajax_tagsearch -> Status: 404, Size: 314 bytes
[info] [4/51] /admin-ajax.php?action=heartbeat -> Status: 404, Size: 314 bytes
[info] [6/51] /admin-ajax.php?action=ajax_query_attachments -> Status: 404, Size: 314 bytes
[info] [8/51] /admin-ajax.php?action=theme_plugin_install -> Status: 404, Size: 314 bytes
[info] [10/51] /admin-ajax.php?action=fetch-list -> Status: 404, Size: 314 bytes
[info] [9/51] /admin-ajax.php?action=uploads -> Status: 404, Size: 314 bytes
[info] [7/51] /admin-ajax.php?action=plugin_install_from_activation -> Status: 404, Size: 314 bytes
[info] [11/51] /admin-ajax.php?action=query-attachments -> Status: 404, Size: 314 bytes
[info] [12/51] /admin-ajax.php?action=edit-comment -> Status: 404, Size: 314 bytes
[info] [2/51] /?rest_route=/wp/v2/settings -> Status: 401, Size: 112 bytes
[info] [13/51] /admin-ajax.php?action=post-heartbeat -> Status: 404, Size: 314 bytes
[info] [14/51] /admin-ajax.php?action=autosave -> Status: 404, Size: 314 bytes
[info] [16/51] /admin-ajax.php?action=spam-comment -> Status: 404, Size: 314 bytes
[info] [15/51] /admin-ajax.php?action=trash-comment -> Status: 404, Size: 314 bytes
[info] [17/51] /admin-ajax.php?action=approve-comment -> Status: 404, Size: 314 bytes
[info] [18/51] /admin-ajax.php?action=unapprove-comment -> Status: 404, Size: 314 bytes
[info] [20/51] /admin-ajax.php?action=replyto-comment -> Status: 404, Size: 314 bytes
[info] [21/51] /admin-ajax.php?action=edit-comment -> Status: 404, Size: 314 bytes
[info] [19/51] /admin-ajax.php?action=delete-comment -> Status: 404, Size: 314 bytes
[info] [22/51] /admin-ajax.php?action=inline-save -> Status: 404, Size: 314 bytes
[info] [23/51] /admin-ajax.php?action=inline-edit-tax -> Status: 404, Size: 314 bytes
[info] [24/51] /admin-ajax.php?action=category-add -> Status: 404, Size: 314 bytes
[info] [25/51] /admin-ajax.php?action=category-delete -> Status: 404, Size: 314 bytes
[info] [26/51] /admin-ajax.php?action=tag-add -> Status: 404, Size: 314 bytes
[info] [27/51] /admin-ajax.php?action=tag-delete -> Status: 404, Size: 314 bytes
[info] [28/51] /admin-ajax.php?action=menu-order -> Status: 404, Size: 314 bytes
[info] [30/51] /admin-ajax.php?action=new-template -> Status: 404, Size: 314 bytes
[info] [31/51] /admin-ajax.php?action=edit-theme-plugin-file -> Status: 404, Size: 314 bytes
[info] [29/51] /admin-ajax.php?action=menu-location -> Status: 404, Size: 314 bytes
[info] [32/51] /admin-ajax.php?action=edit-post-custom-field -> Status: 404, Size: 314 bytes
[info] [33/51] /admin-ajax.php?action=add-vs-get -> Status: 404, Size: 314 bytes
[info] [35/51] /admin-ajax.php?action=ajax-comment-add -> Status: 404, Size: 314 bytes
[info] [34/51] /admin-ajax.php?action=ajax-get-comment -> Status: 404, Size: 314 bytes
[info] [36/51] /admin-ajax.php?action=load-async-css -> Status: 404, Size: 314 bytes
[info] [38/51] /admin-ajax.php?action=wpcron -> Status: 404, Size: 314 bytes
[info] [37/51] /admin-ajax.php?action=wpremove -> Status: 404, Size: 314 bytes
[info] [39/51] /admin-ajax.php?action=parse-shortcode -> Status: 404, Size: 314 bytes
[info] [3/51] /?rest_route=/ -> Status: 200, Size: 197169 bytes
[info] [40/51] /admin-ajax.php?action=preview-widget -> Status: 404, Size: 314 bytes
[info] [41/51] /admin-ajax.php?action=save-widget -> Status: 404, Size: 314 bytes
[info] [42/51] /admin-ajax.php?action=delete-widget -> Status: 404, Size: 314 bytes
[info] [43/51] /admin-ajax.php?action=customize_save_ajax -> Status: 404, Size: 314 bytes
[info] [44/51] /admin-ajax.php?action=nopriv-customize_preview -> Status: 404, Size: 314 bytes
[info] [45/51] /admin-ajax.php?action=ajax_search -> Status: 404, Size: 314 bytes
[info] [46/51] /admin-ajax.php?action=load-more -> Status: 404, Size: 314 bytes
[info] [49/51] /admin-ajax.php?action=cmd -> Status: 404, Size: 314 bytes
[info] [47/51] /admin-ajax.php?action=rce -> Status: 404, Size: 314 bytes
[info] [48/51] /admin-ajax.php?action=exec -> Status: 404, Size: 314 bytes
[info] [50/51] /admin-ajax.php?action=run -> Status: 404, Size: 314 bytes
[info] [51/51] /admin-ajax.php?action=eval -> Status: 404, Size: 314 bytes
[info] === Batch Request Summary ===
[info] Total: 51, Success: 51, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1328150939.txt
[info] === Batch HTTP Request Results ===
Total Requests: 51
Successful: 51
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /wp-content/mu-plugins/
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=ajax_tagsearch
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=heartbeat
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=ajax_query_attachments
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=theme_plugin_install
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=fetch-list
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=uploads
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=plugin_install_from_activation
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=query-attachments
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /admin-ajax.php?action=edit-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /?rest_route=/wp/v2/settings
Status: 401
Size: 112 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Thu, 03 Dec 2026 12:08:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #13 ---
Path: /admin-ajax.php?action=post-heartbeat
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #14 ---
Path: /admin-ajax.php?action=autosave
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #16 ---
Path: /admin-ajax.php?action=spam-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #15 ---
Path: /admin-ajax.php?action=trash-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #17 ---
Path: /admin-ajax.php?action=approve-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #18 ---
Path: /admin-ajax.php?action=unapprove-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #20 ---
Path: /admin-ajax.php?action=replyto-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #21 ---
Path: /admin-ajax.php?action=edit-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #19 ---
Path: /admin-ajax.php?action=delete-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #22 ---
Path: /admin-ajax.php?action=inline-save
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #23 ---
Path: /admin-ajax.php?action=inline-edit-tax
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #24 ---
Path: /admin-ajax.php?action=category-add
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #25 ---
Path: /admin-ajax.php?action=category-delete
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #26 ---
Path: /admin-ajax.php?action=tag-add
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #27 ---
Path: /admin-ajax.php?action=tag-delete
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #28 ---
Path: /admin-ajax.php?action=menu-order
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #30 ---
Path: /admin-ajax.php?action=new-template
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #31 ---
Path: /admin-ajax.php?action=edit-theme-plugin-file
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #29 ---
Path: /admin-ajax.php?action=menu-location
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #32 ---
Path: /admin-ajax.php?action=edit-post-custom-field
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #33 ---
Path: /admin-ajax.php?action=add-vs-get
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #35 ---
Path: /admin-ajax.php?action=ajax-comment-add
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #34 ---
Path: /admin-ajax.php?action=ajax-get-comment
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #36 ---
Path: /admin-ajax.php?action=load-async-css
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #38 ---
Path: /admin-ajax.php?action=wpcron
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #37 ---
Path: /admin-ajax.php?action=wpremove
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #39 ---
Path: /admin-ajax.php?action=parse-shortcode
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
Path: /?rest_route=/
Status: 200
Size: 197169 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:08:25 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 197155

{"name":"RCE","description":"","url":"http:\/\/localhost","home":"http:\/\/localhost","gmt_offset":"-3","timezone_string":"","namespaces":["oembed\/1.0","wp\/v2","wp-site-health\/v1","wp-block-editor\/v1"],"authentication":[],"routes":{"\/":{"namespace":"","methods":["GET"],"endpoints":[{"methods":["GET"],"args":{"context":{"default":"view","required":false}}}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/"}]}},"\/batch\/v1":{"namespace":"","methods":["POST"],"endpoints":[{"methods":["POST"],"args":{"validation":{"type":"string","enum":["require-all-validate","normal"],"default":"normal","required":false},"requests":{"type":"array","maxItems":25,"items":{"type":"object","properties":{"method":{"type":"string","enum":["POST","PUT","PATCH","DELETE"],"default":"POST"},"path":{"type":"string","required":true},"body":{"type":"object","properties":[],"additionalProperties":true},"headers":{"type":"object","properties":[],"additionalProperties":{"type":["string","array"],"items":{"type":"string"}}}}},"required":true}}}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/batch\/v1"}]}},"\/oembed\/1.0":{"namespace":"oembed\/1.0","methods":["GET"],"endpoints":[{"methods":["GET"],"args":{"namespace":{"default":"oembed\/1.0","required":false},"context":{"default":"view","required":false}}}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/oembed\/1.0"}]}},"\/oembed\/1.0\/embed":{"namespace":"oembed\/1.0","methods":["GET"],"endpoints":[{"methods":["GET"],"args":{"url":{"description":"La URL del recurso para el que
... (truncated)

--- Request #40 ---
Path: /admin-ajax.php?action=preview-widget
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #41 ---
Path: /admin-ajax.php?action=save-widget
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #42 ---
Path: /admin-ajax.php?action=delete-widget
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #43 ---
Path: /admin-ajax.php?action=customize_save_ajax
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #44 ---
Path: /admin-ajax.php?action=nopriv-customize_preview
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #45 ---
Path: /admin-ajax.php?action=ajax_search
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #46 ---
Path: /admin-ajax.php?action=load-more
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #49 ---
Path: /admin-ajax.php?action=cmd
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #47 ---
Path: /admin-ajax.php?action=rce
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #48 ---
Path: /admin-ajax.php?action=exec
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #50 ---
Path: /admin-ajax.php?action=run
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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


--- Request #51 ---
Path: /admin-ajax.php?action=eval
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:08:25 GMT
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
[info] 1      /wp-content/mu-plugins/                            404      314       
[info] 5      /admin-ajax.php?action=ajax_tagsearch              404      314       
[info] 4      /admin-ajax.php?action=heartbeat                   404      314       
[info] 6      /admin-ajax.php?action=ajax_query_attachments      404      314       
[info] 8      /admin-ajax.php?action=theme_plugin_install        404      314       
[info] 10     /admin-ajax.php?action=fetch-list                  404      314       
[info] 9      /admin-ajax.php?action=uploads                     404      314       
[info] 7      /admin-ajax.php?action=plugin_install_from_ac...   404      314       
[info] 11     /admin-ajax.php?action=query-attachments           404      314       
[info] 12     /admin-ajax.php?action=edit-comment                404      314       
[info] 2      /?rest_route=/wp/v2/settings                       401      112       
[info] 13     /admin-ajax.php?action=post-heartbeat              404      314       
[info] 14     /admin-ajax.php?action=autosave                    404      314       
[info] 16     /admin-ajax.php?action=spam-comment                404      314       
[info] 15     /admin-ajax.php?action=trash-comment               404      314       
[info] 17     /admin-ajax.php?action=approve-comment             404      314       
[info] 18     /admin-ajax.php?action=unapprove-comment           404      314       
[info] 20     /admin-ajax.php?action=replyto-comment             404      314       
[info] 21     /admin-ajax.php?action=edit-comment                404      314       
[info] 19     /admin-ajax.php?action=delete-comment              404      314       
[info] 22     /admin-ajax.php?action=inline-save                 404      314       
[info] 23     /admin-ajax.php?action=inline-edit-tax             404      314       
[info] 24     /admin-ajax.php?action=category-add                404      314       
[info] 25     /admin-ajax.php?action=category-delete             404      314       
[info] 26     /admin-ajax.php?action=tag-add                     404      314       
[info] 27     /admin-ajax.php?action=tag-delete                  404      314       
[info] 28     /admin-ajax.php?action=menu-order                  404      314       
[info] 30     /admin-ajax.php?action=new-template                404      314       
[info] 31     /admin-ajax.php?action=edit-theme-plugin-file      404      314       
[info] 29     /admin-ajax.php?action=menu-location               404      314       
[info] 32     /admin-ajax.php?action=edit-post-custom-field      404      314       
[info] 33     /admin-ajax.php?action=add-vs-get                  404      314       
[info] 35     /admin-ajax.php?action=ajax-comment-add            404      314       
[info] 34     /admin-ajax.php?action=ajax-get-comment            404      314       
[info] 36     /admin-ajax.php?action=load-async-css              404      314       
[info] 38     /admin-ajax.php?action=wpcron                      404      314       
[info] 37     /admin-ajax.php?action=wpremove                    404      314       
[info] 39     /admin-ajax.php?action=parse-shortcode             404      314       
[info] 3      /?rest_route=/                                     200      197169    
[info] 40     /admin-ajax.php?action=preview-widget              404      314       
[info] 41     /admin-ajax.php?action=save-widget                 404      314       
[info] 42     /admin-ajax.php?action=delete-widget               404      314       
[info] 43     /admin-ajax.php?action=customize_save_ajax         404      314       
[info] 44     /admin-ajax.php?action=nopriv-customize_preview    404      314       
[info] 45     /admin-ajax.php?action=ajax_search                 404      314       
[info] 46     /admin-ajax.php?action=load-more                   404      314       
[info] 49     /admin-ajax.php?action=cmd                         404      314       
[info] 47     /admin-ajax.php?action=rce                         404      314       
[info] 48     /admin-ajax.php?action=exec                        404      314       
[info] 50     /admin-ajax.php?action=run                         404      314       
[info] 51     /admin-ajax.php?action=eval                        404      314       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
