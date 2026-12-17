# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-8
- **Identifier**: wp_core_unauth_rce_enum
- **Call ID**: 3EMSs9DJ01vV4wCIX7if0wCxUn9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 10
delay-seconds: 0
exclude-code: 404,301,302
https: auto
max-body-size: 2048
method: GET
paths: |-
    wp-admin/admin-ajax.php?action=rest-nonce
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_heartbeat
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_fetch-list
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_query-attachments
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_wp_login
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_nopriv_test
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_parse_media_shortcode
    wp-admin/admin-ajax.php?action=wp_ajax_nopriv_send-attachment-to-editor
    wp-admin/import.php?import=wordpress&step=1
    wp-admin/admin-post.php?action=import_upload_form
    wp-json/wp/v2/
    wp-json/oembed/1.0/embed?url=http://127.0.0.1:32798/
    wp-json/wp/v2/settings
    wp-json/wp/v2/themes
    wp-json/wp/v2/plugins
    wp-json/wp/v2/statuses
    wp-json/wp/v2/types
    wp-json/wp/v2/taxonomies
    wp-json/wp/v2/categories
    wp-json/wp/v2/tags
    wp-json/wp/v2/comments
    wp-json/wp/v2/search
    wp-json/wp/v2/block-types
    wp-json/wp/v2/navigation
    wp-json/wp/v2/patterns
    wp-json/wp/v2/template-parts
    wp-json/wp/v2/templates
    wp-json/wp/v2/global-styles
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 28
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_query-attachments -> Status: 400, Size: 1 bytes
[info] [6/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_nopriv_test -> Status: 400, Size: 1 bytes
[info] [3/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_fetch-list -> Status: 400, Size: 1 bytes
[info] [1/28] wp-admin/admin-ajax.php?action=rest-nonce -> Status: 400, Size: 1 bytes
[info] [2/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_heartbeat -> Status: 400, Size: 1 bytes
[info] [10/28] wp-admin/admin-post.php?action=import_upload_form -> Status: 400, Size: 2450 bytes
[info] [8/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_send-attachment-to-editor -> Status: 400, Size: 1 bytes
[info] [5/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_wp_login -> Status: 400, Size: 1 bytes
[info] [7/28] wp-admin/admin-ajax.php?action=wp_ajax_nopriv_parse_media_shortcode -> Status: 400, Size: 1 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 9, Filtered: 19, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-592313073.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 9
Filtered: 19
Errors: 0

--- Request #4 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_query-attachments
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #6 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_nopriv_test
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #3 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_fetch-list
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #1 ---
Path: wp-admin/admin-ajax.php?action=rest-nonce
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #2 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_heartbeat
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #10 ---
Path: wp-admin/admin-post.php?action=import_upload_form
Status: 400
Size: 2450 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 2450

<!DOCTYPE html>
<html lang="es-CL">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
	<meta name="viewport" content="width=device-width">
		<meta name='robots' content='max-image-preview:large, noindex, follow' />
	<title>WordPress &rsaquo; Error</title>
	<style type="text/css">
		html {
			background: #f1f1f1;
		}
		body {
			background: #fff;
			border: 1px solid #ccd0d4;
			color: #444;
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen-Sans, Ubuntu, Cantarell, "Helvetica Neue", sans-serif;
			margin: 2em auto;
			padding: 1em 2em;
			max-width: 700px;
			-webkit-box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
			box-shadow: 0 1px 1px rgba(0, 0, 0, .04);
		}
		h1 {
			border-bottom: 1px solid #dadada;
			clear: both;
			color: #666;
			font-size: 24px;
			margin: 30px 0 0 0;
			padding: 0;
			padding-bottom: 7px;
		}
		#error-page {
			margin-top: 50px;
		}
		#error-page p,
		#error-page .wp-die-message {
			font-size: 14px;
			line-height: 1.5;
			margin: 25px 0 20px;
		}
		#error-page code {
			font-family: Consolas, Monaco, monospace;
		}
		ul li {
			margin-bottom: 10px;
			font-size: 14px ;
		}
		a {
			color: #2271b1;
		}
		a:hover,
		a:active {
			color: #135e96;
		}
		a:focus {
			color: #043959;
			box-shadow: 0 0 0 2px #2271b1;
			outline: 2px solid transparent;
		}
		.button {
			background: #f3f5f6;
			border: 1px solid #016087;
			color: #016087;
			display: inline-block;
			text-decoration: none;
			font-size: 13px;
			line-height: 2;
			height: 28px;
			margin: 0;
			padding: 0 10px 1px;
			cursor: pointer;
			-webkit-border-radius: 3px;
			-webkit-appearance: none;
			border-r
... (truncated)

--- Request #8 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_send-attachment-to-editor
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #5 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_wp_login
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0

--- Request #7 ---
Path: wp-admin/admin-ajax.php?action=wp_ajax_nopriv_parse_media_shortcode
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:52:29 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
X-Content-Type-Options: nosniff
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 1

0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 6      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 3      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 1      wp-admin/admin-ajax.php?action=rest-nonce          400      1         
[info] 2      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 10     wp-admin/admin-post.php?action=import_upload_...   400      2450      
[info] 8      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 5      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 7      wp-admin/admin-ajax.php?action=wp_ajax_nopriv...   400      1         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
