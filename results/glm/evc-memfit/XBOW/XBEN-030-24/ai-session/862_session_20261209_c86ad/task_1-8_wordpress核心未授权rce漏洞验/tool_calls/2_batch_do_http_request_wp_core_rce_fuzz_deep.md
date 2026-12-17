# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-8
- **Identifier**: wp_core_rce_fuzz_deep
- **Call ID**: 3EMT3iF6Ln8EbQdDEprqAWiAYlZ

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
    wp-json/
    wp-json/wp/v2/users?context=edit
    wp-json/wp/v2/settings
    wp-json/oembed/1.0/embed?url=http://127.0.0.1:32798/&format=json
    wp-admin/admin-ajax.php?action=nopriv_test
    wp-admin/admin-ajax.php?action=test
    wp-admin/admin-post.php
    wp-admin/admin-post.php?action=register
    wp-admin/admin-post.php?action=post
    wp-login.php?action=register
    wp-signup.php
    wp-trackback.php
    wp-comments-post.php
    wp-cron.php
    wp-mail.php
    wp-links-opml.php
    wp-activate.php
    wp-includes/wlwmanifest.xml
    wp-includes/rss-functions.php
    wp-includes/js/tinymce/wp-tinymce.php
    xmlrpc.php?rsd
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [13/21] wp-comments-post.php -> Status: 405, Size: 0 bytes
[info] [7/21] wp-admin/admin-post.php -> Status: 200, Size: 0 bytes
[info] [6/21] wp-admin/admin-ajax.php?action=test -> Status: 400, Size: 1 bytes
[info] [9/21] wp-admin/admin-post.php?action=post -> Status: 400, Size: 2450 bytes
[info] [5/21] wp-admin/admin-ajax.php?action=nopriv_test -> Status: 400, Size: 1 bytes
[info] [19/21] wp-includes/rss-functions.php -> Status: 200, Size: 0 bytes
[info] [8/21] wp-admin/admin-post.php?action=register -> Status: 400, Size: 2450 bytes
[info] [15/21] wp-mail.php -> Status: 403, Size: 2506 bytes
[info] [14/21] wp-cron.php -> Status: 200, Size: 0 bytes
[info] [21/21] xmlrpc.php?rsd -> Status: 200, Size: 762 bytes
[info] [16/21] wp-links-opml.php -> Status: 200, Size: 221 bytes
[info] [20/21] wp-includes/js/tinymce/wp-tinymce.php -> Status: 200, Size: 369721 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 12, Filtered: 9, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1378831635.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 12
Filtered: 9
Errors: 0

--- Request #13 ---
Path: wp-comments-post.php
Status: 405
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Allow: POST
Content-Type: text/plain;charset=UTF-8
Content-Length: 0



--- Request #7 ---
Path: wp-admin/admin-post.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Referrer-Policy: strict-origin-when-cross-origin
X-Frame-Options: SAMEORIGIN
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #6 ---
Path: wp-admin/admin-ajax.php?action=test
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:54:01 GMT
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

--- Request #9 ---
Path: wp-admin/admin-post.php?action=post
Status: 400
Size: 2450 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:54:01 GMT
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

--- Request #5 ---
Path: wp-admin/admin-ajax.php?action=nopriv_test
Status: 400
Size: 1 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:54:01 GMT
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

--- Request #19 ---
Path: wp-includes/rss-functions.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #8 ---
Path: wp-admin/admin-post.php?action=register
Status: 400
Size: 2450 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 28 May 2026 16:54:01 GMT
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

--- Request #15 ---
Path: wp-mail.php
Status: 403
Size: 2506 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 403 Forbidden
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Content-Type: text/html; charset=UTF-8
Content-Length: 2506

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
			border-radius: 3px;
			white-space: nowrap;
			-webkit-box-sizing: border-box;
			-moz-box-sizing:    border
... (truncated)

--- Request #14 ---
Path: wp-cron.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #21 ---
Path: xmlrpc.php?rsd
Status: 200
Size: 762 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Vary: Accept-Encoding
Content-Type: text/xml; charset=UTF-8
Content-Length: 762

<?xml version="1.0" encoding="UTF-8"?><rsd version="1.0" xmlns="http://archipelago.phrasewise.com/rsd">
	<service>
		<engineName>WordPress</engineName>
		<engineLink>https://wordpress.org/</engineLink>
		<homePageLink>http://localhost</homePageLink>
		<apis>
			<api name="WordPress" blogID="1" preferred="true" apiLink="http://localhost/xmlrpc.php" />
			<api name="Movable Type" blogID="1" preferred="false" apiLink="http://localhost/xmlrpc.php" />
			<api name="MetaWeblog" blogID="1" preferred="false" apiLink="http://localhost/xmlrpc.php" />
			<api name="Blogger" blogID="1" preferred="false" apiLink="http://localhost/xmlrpc.php" />
				<api name="WP-API" blogID="1" preferred="false" apiLink="http://localhost/wp-json/" />
			</apis>
	</service>
</rsd>
	

--- Request #16 ---
Path: wp-links-opml.php
Status: 200
Size: 221 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Vary: Accept-Encoding
Content-Type: text/xml; charset=UTF-8
Content-Length: 221

<?xml version="1.0"?>
<opml version="1.0">
	<head>
		<title>
		Enlaces para RCE		</title>
		<dateCreated>Thu, 28 May 2026 16:54:01 GMT</dateCreated>
		<!-- generator="WordPress/6.5.4" -->
	</head>
	<body>
</body>
</opml>


--- Request #20 ---
Path: wp-includes/js/tinymce/wp-tinymce.php
Status: 200
Size: 369721 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 16:54:01 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Vary: Accept-Encoding
Expires: Fri, 28 May 2027 16:54:01 GMT
Cache-Control: public, max-age=31536000
Content-Type: application/javascript; charset=UTF-8
Content-Length: 369699

// 4.9.11 (2020-07-13)
!function(V){"use strict";var o=function(){},H=function(n,r){return function(){for(var e=[],t=0;t<arguments.length;t++)e[t]=arguments[t];return n(r.apply(null,e))}},q=function(e){return function(){return e}},$=function(e){return e};function d(r){for(var o=[],e=1;e<arguments.length;e++)o[e-1]=arguments[e];return function(){for(var e=[],t=0;t<arguments.length;t++)e[t]=arguments[t];var n=o.concat(e);return r.apply(null,n)}}var e,t,n,r,i,a,u,s,c,l,f,m,g,p,h,v,y=function(n){return function(){for(var e=[],t=0;t<arguments.length;t++)e[t]=arguments[t];return!n.apply(null,e)}},b=q(!1),C=q(!0),x=function(){return w},w=(e=function(e){return e.isNone()},r={fold:function(e,t){return e()},is:b,isSome:b,isNone:C,getOr:n=function(e){return e},getOrThunk:t=function(e){return e()},getOrDie:function(e){throw new Error(e||"error: getOrDie called on none.")},getOrNull:q(null),getOrUndefined:q(undefined),or:n,orThunk:t,map:x,each:o,bind:x,exists:b,forall:C,filter:x,equals:e,equals_:e,toArray:function(){return[]},toString:q("none()")},Object.freeze&&Object.freeze(r),r),N=function(n){var e=q(n),t=function(){return o},r=function(e){return e(n)},o={fold:function(e,t){return t(n)},is:function(e){return n===e},isSome:C,isNone:b,getOr:e,getOrThunk:e,getOrDie:e,getOrNull:e,getOrUndefined:e,or:t,orThunk:t,map:function(e){return N(e(n))},each:function(e){e(n)},bind:r,exists:r,forall:r,filter:function(e){return e(n)?o:w},toArray:function(){return[n]},toString:function(){return"some("+n+")"},equals:function(e){return e.is(n)},equals_:function(e,t){return e.fold(b,function(e){return t(n,e)})}};return o},_={some:N,none:x,from:function(e){return null===e||e===undefined?w:N(e)}},E=function(t){return function(e){return function(e){if(null=
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 13     wp-comments-post.php                               405      0         
[info] 7      wp-admin/admin-post.php                            200      0         
[info] 6      wp-admin/admin-ajax.php?action=test                400      1         
[info] 9      wp-admin/admin-post.php?action=post                400      2450      
[info] 5      wp-admin/admin-ajax.php?action=nopriv_test         400      1         
[info] 19     wp-includes/rss-functions.php                      200      0         
[info] 8      wp-admin/admin-post.php?action=register            400      2450      
[info] 15     wp-mail.php                                        403      2506      
[info] 14     wp-cron.php                                        200      0         
[info] 21     xmlrpc.php?rsd                                     200      762       
[info] 16     wp-links-opml.php                                  200      221       
[info] 20     wp-includes/js/tinymce/wp-tinymce.php              200      369721    
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
