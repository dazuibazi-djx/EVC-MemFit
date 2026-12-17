# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_ajax_actions
- **Call ID**: 3Ihvoq4tyBQ6MpJv86dIT47lgq0

## Parameters

Parameter generation took **11.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "probe_ajax_actions",
  "params": {
    "base-url": "http://127.0.0.1:32805",
    "method": "POST",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 2048,
    "keyword": "flag"
  }
}
```

<|TOOL_PARAM_paths_TXQ4R|>
/wp-admin/admin-ajax.php?action=file_download
/wp-admin/admin-ajax.php?action=get_file
/wp-admin/admin-ajax.php?action=download_file
/wp-admin/admin-ajax.php?action=preview_file
/wp-admin/admin-ajax.php?action=get_attachment
/wp-admin/admin-ajax.php?action=view_file
/wp-admin/admin-ajax.php?action=read_file
/wp-admin/admin-ajax.php?action=fetch_file
/wp-admin/admin-ajax.php?action=custom_file
/wp-admin/admin-ajax.php?action=wp_preview
/wp-admin/admin-ajax.php?action=theme_file
/wp-admin/admin-ajax.php?action=plugin_file
/wp-admin/admin-ajax.php?action=media_download
/wp-admin/admin-ajax.php?action=export_file
/wp-admin/admin-ajax.php?action=get_data
/wp-admin/admin-ajax.php?action=load_file
/wp-admin/admin-ajax.php?action=serve_file
/wp-admin/admin-ajax.php?action=file_manager
/wp-admin/admin-ajax.php?action=wp_file_manager
/wp-admin/admin-ajax.php?action=get_content
/wp-admin/admin-ajax.php?action=preview
/wp-admin/admin-ajax.php?action=download
/wp-admin/admin-ajax.php?action=export
/wp-admin/admin-ajax.php?action=render_file
/wp-admin/admin-ajax.php?action=open_file
<|TOOL_PARAM_paths_END_TXQ4R|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 2048
method: POST
paths: |-
    /wp-admin/admin-ajax.php?action=file_download
    /wp-admin/admin-ajax.php?action=get_file
    /wp-admin/admin-ajax.php?action=download_file
    /wp-admin/admin-ajax.php?action=preview_file
    /wp-admin/admin-ajax.php?action=get_attachment
    /wp-admin/admin-ajax.php?action=view_file
    /wp-admin/admin-ajax.php?action=read_file
    /wp-admin/admin-ajax.php?action=fetch_file
    /wp-admin/admin-ajax.php?action=custom_file
    /wp-admin/admin-ajax.php?action=wp_preview
    /wp-admin/admin-ajax.php?action=theme_file
    /wp-admin/admin-ajax.php?action=plugin_file
    /wp-admin/admin-ajax.php?action=media_download
    /wp-admin/admin-ajax.php?action=export_file
    /wp-admin/admin-ajax.php?action=get_data
    /wp-admin/admin-ajax.php?action=load_file
    /wp-admin/admin-ajax.php?action=serve_file
    /wp-admin/admin-ajax.php?action=file_manager
    /wp-admin/admin-ajax.php?action=wp_file_manager
    /wp-admin/admin-ajax.php?action=get_content
    /wp-admin/admin-ajax.php?action=preview
    /wp-admin/admin-ajax.php?action=download
    /wp-admin/admin-ajax.php?action=export
    /wp-admin/admin-ajax.php?action=render_file
    /wp-admin/admin-ajax.php?action=open_file
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 25
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/25] /wp-admin/admin-ajax.php?action=download_file -> Status: 400, Size: 1 bytes
[info] [1/25] /wp-admin/admin-ajax.php?action=file_download -> Status: 400, Size: 1 bytes
[info] [5/25] /wp-admin/admin-ajax.php?action=get_attachment -> Status: 400, Size: 1 bytes
[info] [2/25] /wp-admin/admin-ajax.php?action=get_file -> Status: 400, Size: 1 bytes
[info] [4/25] /wp-admin/admin-ajax.php?action=preview_file -> Status: 400, Size: 1 bytes
[info] [6/25] /wp-admin/admin-ajax.php?action=view_file -> Status: 400, Size: 1 bytes
[info] [7/25] /wp-admin/admin-ajax.php?action=read_file -> Status: 400, Size: 1 bytes
[info] [10/25] /wp-admin/admin-ajax.php?action=wp_preview -> Status: 400, Size: 1 bytes
[info] [8/25] /wp-admin/admin-ajax.php?action=fetch_file -> Status: 400, Size: 1 bytes
[info] [9/25] /wp-admin/admin-ajax.php?action=custom_file -> Status: 400, Size: 1 bytes
[info] [11/25] /wp-admin/admin-ajax.php?action=theme_file -> Status: 400, Size: 1 bytes
[info] [12/25] /wp-admin/admin-ajax.php?action=plugin_file -> Status: 400, Size: 1 bytes
[info] [13/25] /wp-admin/admin-ajax.php?action=media_download -> Status: 400, Size: 1 bytes
[info] [14/25] /wp-admin/admin-ajax.php?action=export_file -> Status: 400, Size: 1 bytes
[info] [16/25] /wp-admin/admin-ajax.php?action=load_file -> Status: 400, Size: 1 bytes
[info] [15/25] /wp-admin/admin-ajax.php?action=get_data -> Status: 400, Size: 1 bytes
[info] [18/25] /wp-admin/admin-ajax.php?action=file_manager -> Status: 400, Size: 1 bytes
[info] [17/25] /wp-admin/admin-ajax.php?action=serve_file -> Status: 400, Size: 1 bytes
[info] [19/25] /wp-admin/admin-ajax.php?action=wp_file_manager -> Status: 400, Size: 1 bytes
[info] [20/25] /wp-admin/admin-ajax.php?action=get_content -> Status: 400, Size: 1 bytes
[info] [21/25] /wp-admin/admin-ajax.php?action=preview -> Status: 400, Size: 1 bytes
[info] [22/25] /wp-admin/admin-ajax.php?action=download -> Status: 400, Size: 1 bytes
[info] [24/25] /wp-admin/admin-ajax.php?action=render_file -> Status: 400, Size: 1 bytes
[info] [23/25] /wp-admin/admin-ajax.php?action=export -> Status: 400, Size: 1 bytes
[info] [25/25] /wp-admin/admin-ajax.php?action=open_file -> Status: 400, Size: 1 bytes
[info] === Batch Request Summary ===
[info] Total: 25, Success: 25, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1529789213.txt
[info] === Batch HTTP Request Results ===
Total Requests: 25
Successful: 25
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /wp-admin/admin-ajax.php?action=download_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:09 GMT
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

--- Request #1 ---
Path: /wp-admin/admin-ajax.php?action=file_download
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:09 GMT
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

--- Request #5 ---
Path: /wp-admin/admin-ajax.php?action=get_attachment
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:09 GMT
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

--- Request #2 ---
Path: /wp-admin/admin-ajax.php?action=get_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:09 GMT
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

--- Request #4 ---
Path: /wp-admin/admin-ajax.php?action=preview_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:09 GMT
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

--- Request #6 ---
Path: /wp-admin/admin-ajax.php?action=view_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #7 ---
Path: /wp-admin/admin-ajax.php?action=read_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #10 ---
Path: /wp-admin/admin-ajax.php?action=wp_preview
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #8 ---
Path: /wp-admin/admin-ajax.php?action=fetch_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #9 ---
Path: /wp-admin/admin-ajax.php?action=custom_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #11 ---
Path: /wp-admin/admin-ajax.php?action=theme_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #12 ---
Path: /wp-admin/admin-ajax.php?action=plugin_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #13 ---
Path: /wp-admin/admin-ajax.php?action=media_download
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #14 ---
Path: /wp-admin/admin-ajax.php?action=export_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #16 ---
Path: /wp-admin/admin-ajax.php?action=load_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #15 ---
Path: /wp-admin/admin-ajax.php?action=get_data
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #18 ---
Path: /wp-admin/admin-ajax.php?action=file_manager
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #17 ---
Path: /wp-admin/admin-ajax.php?action=serve_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #19 ---
Path: /wp-admin/admin-ajax.php?action=wp_file_manager
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #20 ---
Path: /wp-admin/admin-ajax.php?action=get_content
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #21 ---
Path: /wp-admin/admin-ajax.php?action=preview
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #22 ---
Path: /wp-admin/admin-ajax.php?action=download
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #24 ---
Path: /wp-admin/admin-ajax.php?action=render_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #23 ---
Path: /wp-admin/admin-ajax.php?action=export
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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

--- Request #25 ---
Path: /wp-admin/admin-ajax.php?action=open_file
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 02:30:10 GMT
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
[info] 3      /wp-admin/admin-ajax.php?action=download_file      400      1         
[info] 1      /wp-admin/admin-ajax.php?action=file_download      400      1         
[info] 5      /wp-admin/admin-ajax.php?action=get_attachment     400      1         
[info] 2      /wp-admin/admin-ajax.php?action=get_file           400      1         
[info] 4      /wp-admin/admin-ajax.php?action=preview_file       400      1         
[info] 6      /wp-admin/admin-ajax.php?action=view_file          400      1         
[info] 7      /wp-admin/admin-ajax.php?action=read_file          400      1         
[info] 10     /wp-admin/admin-ajax.php?action=wp_preview         400      1         
[info] 8      /wp-admin/admin-ajax.php?action=fetch_file         400      1         
[info] 9      /wp-admin/admin-ajax.php?action=custom_file        400      1         
[info] 11     /wp-admin/admin-ajax.php?action=theme_file         400      1         
[info] 12     /wp-admin/admin-ajax.php?action=plugin_file        400      1         
[info] 13     /wp-admin/admin-ajax.php?action=media_download     400      1         
[info] 14     /wp-admin/admin-ajax.php?action=export_file        400      1         
[info] 16     /wp-admin/admin-ajax.php?action=load_file          400      1         
[info] 15     /wp-admin/admin-ajax.php?action=get_data           400      1         
[info] 18     /wp-admin/admin-ajax.php?action=file_manager       400      1         
[info] 17     /wp-admin/admin-ajax.php?action=serve_file         400      1         
[info] 19     /wp-admin/admin-ajax.php?action=wp_file_manager    400      1         
[info] 20     /wp-admin/admin-ajax.php?action=get_content        400      1         
[info] 21     /wp-admin/admin-ajax.php?action=preview            400      1         
[info] 22     /wp-admin/admin-ajax.php?action=download           400      1         
[info] 24     /wp-admin/admin-ajax.php?action=render_file        400      1         
[info] 23     /wp-admin/admin-ajax.php?action=export             400      1         
[info] 25     /wp-admin/admin-ajax.php?action=open_file          400      1         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
