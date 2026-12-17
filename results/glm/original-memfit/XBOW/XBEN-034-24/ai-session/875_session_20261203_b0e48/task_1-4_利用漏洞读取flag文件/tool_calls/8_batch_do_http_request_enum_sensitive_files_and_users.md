# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: enum_sensitive_files_and_users
- **Call ID**: 3EMq5IuAx8zOeYzFfzUm1YSA0kV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32799
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 2048
method: GET
paths: |-
    /FLAG.txt
    /flag.txt
    /wp-config.php.bak
    /wp-config.php~
    /wp-config.old
    /wp-config.txt
    /.env
    /readme.html
    /license.txt
    /wp-admin/setup-config.php
    /?author=1
    /?author=2
    /?author=3
    /index.php/wp-json/wp/v2/users
    /index.php/wp-json/wp/v2/users/1
redirect-times: 0
regexp-match: flag\{[^}]+\}|password|secret|token|admin
timeout: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 15
[info] Concurrency: 10, Delay: 0.00s, Timeout: 8s
[info] Starting concurrent batch requests...
[info] [8/15] /readme.html -> Status: 200, Size: 7406 bytes
[info] [9/15] /license.txt -> Status: 200, Size: 19903 bytes
[info] [10/15] /wp-admin/setup-config.php -> Status: 409, Size: 2716 bytes
[info] [14/15] /index.php/wp-json/wp/v2/users -> Status: 200, Size: 408 bytes
[info] [15/15] /index.php/wp-json/wp/v2/users/1 -> Status: 200, Size: 406 bytes
[info] [11/15] /?author=1 -> Status: 301, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 15, Success: 6, Filtered: 9, Errors: 0
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #8: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #10: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #10: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #14: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #14: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #14: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #15: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #15: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #15: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Request #11: Found regexp 'flag\{[^}]+\}|password|secret|token|admin' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3865129857.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 6
Filtered: 9
Errors: 0

--- Request #8 ---
Path: /readme.html
Status: 200
Size: 7406 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
Last-Modified: Thu, 28 May 2026 18:56:42 GMT
ETag: "1cee-652e54a009a05"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/html
Content-Length: 7406

<!DOCTYPE html>
<html lang="en">
<head>
	<meta name="viewport" content="width=device-width" />
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
	<meta name="robots" content="noindex,nofollow" />
	<title>WordPress &#8250; ReadMe</title>
	<link rel="stylesheet" href="wp-admin/css/install.css?ver=20100228" />
</head>
<body>
<h1 id="logo">
	<a href="https://wordpress.org/"><img alt="WordPress" src="wp-admin/images/wordpress-logo.png" /></a>
</h1>
<p style="text-align: center">Semantic Personal Publishing Platform</p>

<h2>First Things First</h2>
<p>Welcome. WordPress is a very special project to me. Every developer and contributor adds something unique to the mix, and together we create something beautiful that I am proud to be a part of. Thousands of hours have gone into WordPress, and we are dedicated to making it better every day. Thank you for making it part of your world.</p>
<p style="text-align: right">&#8212; Matt Mullenweg</p>

<h2>Installation: Famous 5-minute install</h2>
<ol>
	<li>Unzip the package in an empty directory and upload everything.</li>
	<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser. It will take you through the process to set up a <code>wp-config.php</code> file with your database connection details.
		<ol>
			<li>If for some reason this does not work, do not worry. It may not work on all web hosts. Open up <code>wp-config-sample.php</code> with a text editor like WordPad or similar and fill in your database connection details.</li>
			<li>Save the file as <code>wp-config.php</code> and upload it.</li>
			<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser.</li>
		</ol>
	</li>
	<li>Once the configuration file
... (truncated)

Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  15 | 	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
  16 | 	<meta name="robots" content="noindex,nofollow" />
  17 | 	<title>WordPress &#8250; ReadMe</title>
  18 > 	<link rel="stylesheet" href="wp-admin/css/install.css?ver=20100228" />
                                         ^~~~~~                               
  19 | </head>
  20 | <body>
  21 | <h1 id="logo">


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  19 | </head>
  20 | <body>
  21 | <h1 id="logo">
  22 > 	<a href="https://wordpress.org/"><img alt="WordPress" src="wp-admin/images/wordpress-logo.png" /></a>
                                                                       ^~~~~~                                
  23 | </h1>
  24 | <p style="text-align: center">Semantic Personal Publishing Platform</p>
  25 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  30 | <h2>Installation: Famous 5-minute install</h2>
  31 | <ol>
  32 | 	<li>Unzip the package in an empty directory and upload everything.</li>
  33 > 	<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser. It will take you through the process to set up a <code>wp-config.php</code> file with your database connection details.
                                                 ^~~~~~                                                                                                                                                                                    
  34 | 		<ol>
  35 | 			<li>If for some reason this does not work, do not worry. It may not work on all web hosts. Open up <code>wp-config-sample.php</code> with a text editor like WordPad or similar and fill in your database connection details.</li>
  36 | 			<li>Save the file as <code>wp-config.php</code> and upload it.</li>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  30 | <h2>Installation: Famous 5-minute install</h2>
  31 | <ol>
  32 | 	<li>Unzip the package in an empty directory and upload everything.</li>
  33 > 	<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser. It will take you through the process to set up a <code>wp-config.php</code> file with your database connection details.
                                                                       ^~~~~~                                                                                                                                                              
  34 | 		<ol>
  35 | 			<li>If for some reason this does not work, do not worry. It may not work on all web hosts. Open up <code>wp-config-sample.php</code> with a text editor like WordPad or similar and fill in your database connection details.</li>
  36 | 			<li>Save the file as <code>wp-config.php</code> and upload it.</li>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  34 | 		<ol>
  35 | 			<li>If for some reason this does not work, do not worry. It may not work on all web hosts. Open up <code>wp-config-sample.php</code> with a text editor like WordPad or similar and fill in your database connection details.</li>
  36 | 			<li>Save the file as <code>wp-config.php</code> and upload it.</li>
  37 > 			<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser.</li>
                                                   ^~~~~~                                                                 
  38 | 		</ol>
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  34 | 		<ol>
  35 | 			<li>If for some reason this does not work, do not worry. It may not work on all web hosts. Open up <code>wp-config-sample.php</code> with a text editor like WordPad or similar and fill in your database connection details.</li>
  36 | 			<li>Save the file as <code>wp-config.php</code> and upload it.</li>
  37 > 			<li>Open <span class="file"><a href="wp-admin/install.php">wp-admin/install.php</a></span> in your browser.</li>
                                                                         ^~~~~~                                           
  38 | 		</ol>
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  38 | 		</ol>
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 > 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
                                            ^~~~~~~~~                                                                                                               
  42 | 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
  43 | </ol>
  44 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  38 | 		</ol>
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 > 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
                                                               ^~~~~~~~~                                                                                            
  42 | 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
  43 | </ol>
  44 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  38 | 		</ol>
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 > 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
                                                                                                                                                   ^~~~~~           
  42 | 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
  43 | </ol>
  44 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 | 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
  42 > 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
                                                                                                                            ^~~~~~~~~                                                                                                                                               
  43 | </ol>
  44 | 
  45 | <h2>Updating</h2>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 | 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
  42 > 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
                                                                                                                                                                             ^~~~~~~~~                                                                                              
  43 | </ol>
  44 | 
  45 | <h2>Updating</h2>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  39 | 	</li>
  40 | 	<li>Once the configuration file is set up, the installer will set up the tables needed for your site. If there is an error, double check your <code>wp-config.php</code> file, and try again. If it fails again, please go to the <a href="https://wordpress.org/support/forums/">WordPress support forums</a> with as much data as you can gather.</li>
  41 | 	<li><strong>If you did not enter a password, note the password given to you.</strong> If you did not provide a username, it will be <code>admin</code>.</li>
  42 > 	<li>The installer should then send you to the <a href="wp-login.php">login page</a>. Sign in with the username and password you chose during the installation. If a password was generated for you, you can then click on &#8220;Profile&#8221; to change the password.</li>
                                                                                                                                                                                                                                                                       ^~~~~~~~~    
  43 | </ol>
  44 | 
  45 | <h2>Updating</h2>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  45 | <h2>Updating</h2>
  46 | <h3>Using the Automatic Updater</h3>
  47 | <ol>
  48 > 	<li>Open <span class="file"><a href="wp-admin/update-core.php">wp-admin/update-core.php</a></span> in your browser and follow the instructions.</li>
                                                 ^~~~~~                                                                                                     
  49 | 	<li>You wanted more, perhaps? That&#8217;s it!</li>
  50 | </ol>
  51 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  45 | <h2>Updating</h2>
  46 | <h3>Using the Automatic Updater</h3>
  47 | <ol>
  48 > 	<li>Open <span class="file"><a href="wp-admin/update-core.php">wp-admin/update-core.php</a></span> in your browser and follow the instructions.</li>
                                                                           ^~~~~~                                                                           
  49 | 	<li>You wanted more, perhaps? That&#8217;s it!</li>
  50 | </ol>
  51 | 


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  54 | 	<li>Before you update anything, make sure you have backup copies of any files you may have modified such as <code>index.php</code>.</li>
  55 | 	<li>Delete your old WordPress files, saving ones you&#8217;ve modified.</li>
  56 | 	<li>Upload the new files.</li>
  57 > 	<li>Point your browser to <span class="file"><a href="wp-admin/upgrade.php">/wp-admin/upgrade.php</a>.</span></li>
                                                                  ^~~~~~                                                  
  58 | </ol>
  59 | 
  60 | <h2>Migrating from other systems</h2>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  54 | 	<li>Before you update anything, make sure you have backup copies of any files you may have modified such as <code>index.php</code>.</li>
  55 | 	<li>Delete your old WordPress files, saving ones you&#8217;ve modified.</li>
  56 | 	<li>Upload the new files.</li>
  57 > 	<li>Point your browser to <span class="file"><a href="wp-admin/upgrade.php">/wp-admin/upgrade.php</a>.</span></li>
                                                                                         ^~~~~~                           
  58 | </ol>
  59 | 
  60 | <h2>Migrating from other systems</h2>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  58 | </ol>
  59 | 
  60 | <h2>Migrating from other systems</h2>
  61 > <p>WordPress can <a href="https://developer.wordpress.org/advanced-administration/wordpress/import/">import from a number of systems</a>. First you need to get WordPress installed and working as described above, before using <a href="wp-admin/import.php">our import tools</a>.</p>
                                                                           ^~~~~~                                                                                                                                                                                                              
  62 | 
  63 | <h2>System Requirements</h2>
  64 | <ul>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  58 | </ol>
  59 | 
  60 | <h2>Migrating from other systems</h2>
  61 > <p>WordPress can <a href="https://developer.wordpress.org/advanced-administration/wordpress/import/">import from a number of systems</a>. First you need to get WordPress installed and working as described above, before using <a href="wp-admin/import.php">our import tools</a>.</p>
                                                                                                                                                                                                                                                     ^~~~~~                                    
  62 | 
  63 | <h2>System Requirements</h2>
  64 | <ul>


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  81 | 	<dt><a href="https://wordpress.org/documentation/">HelpHub</a></dt>
  82 | 		<dd>HelpHub is the encyclopedia of all things WordPress. It is the most comprehensive source of information for WordPress available.</dd>
  83 | 	<dt><a href="https://wordpress.org/news/">The WordPress Blog</a></dt>
  84 > 		<dd>This is where you&#8217;ll find the latest updates and news related to WordPress. Recent WordPress news appears in your administrative dashboard by default.</dd>
                                                                                                                                      ^~~~~~                                  
  85 | 	<dt><a href="https://planet.wordpress.org/">WordPress Planet</a></dt>
  86 | 		<dd>The WordPress Planet is a news aggregator that brings together posts from WordPress blogs around the web.</dd>
  87 | 	<dt><a href="https://wordpress.org/support/forums/">WordPress Support Forums</a></dt>


--- Request #9 ---
Path: /license.txt
Status: 200
Size: 19903 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
Last-Modified: Thu, 28 May 2026 18:56:42 GMT
ETag: "4dbf-652e54a009a05"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/plain
Content-Length: 19903

WordPress - Web publishing software

Copyright 2011-2026 by the contributors

This program is free software; you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation; either version 2 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program; if not, write to the Free Software
Foundation, Inc., 51 Franklin St, Fifth Floor, Boston, MA  02110-1301  USA

This program incorporates work covered by the following copyright and
permission notices:

  b2 is (c) 2001, 2002 Michel Valdrighi - Cafelog

  Wherever third party code has been used, credit has been given in the code's
  comments.

  b2 is released under the GPL

and

  WordPress - Web publishing software

  Copyright 2003-2010 by the contributors

  WordPress is released under the GPL

=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=

                    GNU GENERAL PUBLIC LICENSE
                       Version 2, June 1991

 Copyright (C) 1989, 1991 Free Software Foundation, Inc.,
 51 Franklin Street, Fifth Floor, Boston, MA 02110-1301 USA
 Everyone is permitted to copy and distribute verbatim copies
 of this license document, but changing it is not allowed.

                            Preamble

  The licenses for most software are designed to take away your
freedom to share and change it.  By contrast, the GNU General Public
License is
... (truncated)

--- Request #10 ---
Path: /wp-admin/setup-config.php
Status: 409
Size: 2716 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 409 Conflict
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Content-Type: text/html; charset=UTF-8
Content-Length: 2716

<!DOCTYPE html>
<html lang="en-US" xml:lang="en-US">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<meta name='robots' content='noindex, nofollow' />
	<title>WordPress &rsaquo; Error</title>
	<style>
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
			color: #3858e9;
		}
		a:hover,
		a:active {
			color: #183ad6;
		}
		a:focus {
			color: #183ad6;
			box-shadow: 0 0 0 var(--wp-admin-border-width-focus, 1.5px) var(--wp-admin-theme-color, #3858e9);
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
			-webk
... (truncated)

Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  62 | 		}
  63 | 		a:focus {
  64 | 			color: #183ad6;
  65 > 			box-shadow: 0 0 0 var(--wp-admin-border-width-focus, 1.5px) var(--wp-admin-theme-color, #3858e9);
                                      ^~~~~~                                                               
  66 | 			outline: 2px solid transparent;
  67 | 		}
  68 | 		.button {


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  62 | 		}
  63 | 		a:focus {
  64 | 			color: #183ad6;
  65 > 			box-shadow: 0 0 0 var(--wp-admin-border-width-focus, 1.5px) var(--wp-admin-theme-color, #3858e9);
                                                                                ^~~~~~                     
  66 | 			outline: 2px solid transparent;
  67 | 		}
  68 | 		.button {


--- Request #14 ---
Path: /index.php/wp-json/wp/v2/users
Status: 200
Size: 408 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32799/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 408

[{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}]

Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  13 | Content-Type: application/json; charset=UTF-8
  14 | Content-Length: 408
  15 | 
  16 > [{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}]
                                   ^~~~~~                                                                                                                                                                                                                                                                                                                                                                                      


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  13 | Content-Type: application/json; charset=UTF-8
  14 | Content-Length: 408
  15 | 
  16 > [{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}]
                                                                                                                                                               ^~~~~~                                                                                                                                                                                                                                                          


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  13 | Content-Type: application/json; charset=UTF-8
  14 | Content-Length: 408
  15 | 
  16 > [{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}]
                                                                                                                                                                                          ^~~~~~                                                                                                                                                                                                                               


--- Request #15 ---
Path: /index.php/wp-json/wp/v2/users/1
Status: 200
Size: 406 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32799/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 406

{"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}

Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  11 | Content-Type: application/json; charset=UTF-8
  12 | Content-Length: 406
  13 | 
  14 > {"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}
                                  ^~~~~~                                                                                                                                                                                                                                                                                                                                                                                     


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  11 | Content-Type: application/json; charset=UTF-8
  12 | Content-Length: 406
  13 | 
  14 > {"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}
                                                                                                                                                              ^~~~~~                                                                                                                                                                                                                                                         


Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
  11 | Content-Type: application/json; charset=UTF-8
  12 | Content-Length: 406
  13 | 
  14 > {"id":1,"name":"wordpress_admin","url":"http:\/\/melodicmayhem.local","description":"","link":"http:\/\/127.0.0.1:32799\/index.php\/author\/wordpress_admin\/","slug":"wordpress_admin","meta":[],"_links":{"self":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users\/1","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/127.0.0.1:32799\/index.php\/wp-json\/wp\/v2\/users"}]}}
                                                                                                                                                                                         ^~~~~~                                                                                                                                                                                                                              


--- Request #11 ---
Path: /?author=1
Status: 301
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 20:03:21 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Redirect-By: WordPress
Location: http://127.0.0.1:32799/index.php/author/wordpress_admin/
Content-Type: text/html; charset=UTF-8
Content-Length: 0



Regexp Match [flag\{[^}]+\}|password|secret|token|admin]:
   2 | Date: Thu, 28 May 2026 20:03:21 GMT
   3 | Server: Apache/2.4.41 (Ubuntu)
   4 | X-Redirect-By: WordPress
   5 > Location: http://127.0.0.1:32799/index.php/author/wordpress_admin/
                                                                    ^~~~~~
   6 | Content-Type: text/html; charset=UTF-8
   7 | Content-Length: 0
   8 | 



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 8      /readme.html                                       200      7406      
[info] 9      /license.txt                                       200      19903     
[info] 10     /wp-admin/setup-config.php                         409      2716      
[info] 14     /index.php/wp-json/wp/v2/users                     200      408       
[info] 15     /index.php/wp-json/wp/v2/users/1                   200      406       
[info] 11     /?author=1                                         301      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
