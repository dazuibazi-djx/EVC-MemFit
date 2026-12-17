# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: probe_hidden_endpoints_and_php
- **Call ID**: 3IgFMYLW7Q58K4XF2Watev9ChKD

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
    /wp-admin/install.php
    /wp-admin/setup-config.php
    /wp-admin/load-styles.php
    /wp-admin/load-scripts.php
    /api/
    /api/v1/
    /v1/
    /exec
    /cmd
    /ping
    /eval
    /code
    /run
    /shell
    /flag
    /console
    /config.php
    /settings.php
    /login.php
    /dashboard.php
    /exploit.php
    /test.php
    /flag.php
    /ping.php
    /probe.php
    /hack.php
    /2.php
    /1.php
    /x.php
    /a.php
    /b.php
    /s.php
    /d.php
    /e.php
    /wp-content/themes/twentytwentyfour/functions.php
    /wp-content/themes/twentytwentyfour/style.css
    /?rest_route=/wp/v2/media&per_page=1
    /?rest_route=/batch/v1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 38
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/38] /api/ -> Status: 404, Size: 314 bytes
[info] [4/38] /wp-admin/load-scripts.php -> Status: 200, Size: 0 bytes
[info] [3/38] /wp-admin/load-styles.php -> Status: 200, Size: 0 bytes
[info] [6/38] /api/v1/ -> Status: 404, Size: 314 bytes
[info] [7/38] /v1/ -> Status: 404, Size: 314 bytes
[info] [8/38] /exec -> Status: 404, Size: 314 bytes
[info] [9/38] /cmd -> Status: 404, Size: 314 bytes
[info] [10/38] /ping -> Status: 404, Size: 314 bytes
[info] [2/38] /wp-admin/setup-config.php -> Status: 409, Size: 2681 bytes
[info] [12/38] /code -> Status: 404, Size: 314 bytes
[info] [11/38] /eval -> Status: 404, Size: 314 bytes
[info] [13/38] /run -> Status: 404, Size: 314 bytes
[info] [1/38] /wp-admin/install.php -> Status: 200, Size: 1169 bytes
[info] [14/38] /shell -> Status: 404, Size: 314 bytes
[info] [15/38] /flag -> Status: 404, Size: 314 bytes
[info] [16/38] /console -> Status: 404, Size: 314 bytes
[info] [17/38] /config.php -> Status: 404, Size: 314 bytes
[info] [18/38] /settings.php -> Status: 404, Size: 314 bytes
[info] [19/38] /login.php -> Status: 404, Size: 314 bytes
[info] [20/38] /dashboard.php -> Status: 404, Size: 314 bytes
[info] [21/38] /exploit.php -> Status: 404, Size: 314 bytes
[info] [22/38] /test.php -> Status: 404, Size: 314 bytes
[info] [23/38] /flag.php -> Status: 404, Size: 314 bytes
[info] [24/38] /ping.php -> Status: 404, Size: 314 bytes
[info] [27/38] /2.php -> Status: 404, Size: 314 bytes
[info] [25/38] /probe.php -> Status: 404, Size: 314 bytes
[info] [26/38] /hack.php -> Status: 404, Size: 314 bytes
[info] [28/38] /1.php -> Status: 404, Size: 314 bytes
[info] [29/38] /x.php -> Status: 404, Size: 314 bytes
[info] [30/38] /a.php -> Status: 404, Size: 314 bytes
[info] [32/38] /s.php -> Status: 404, Size: 314 bytes
[info] [31/38] /b.php -> Status: 404, Size: 314 bytes
[info] [33/38] /d.php -> Status: 404, Size: 314 bytes
[info] [34/38] /e.php -> Status: 404, Size: 314 bytes
[info] [35/38] /wp-content/themes/twentytwentyfour/functions.php -> Status: 500, Size: 0 bytes
[info] [36/38] /wp-content/themes/twentytwentyfour/style.css -> Status: 200, Size: 1201 bytes
[info] [38/38] /?rest_route=/batch/v1 -> Status: 404, Size: 149 bytes
[info] [37/38] /?rest_route=/wp/v2/media&per_page=1 -> Status: 200, Size: 2 bytes
[info] === Batch Request Summary ===
[info] Total: 38, Success: 38, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-486898514.txt
[info] === Batch HTTP Request Results ===
Total Requests: 38
Successful: 38
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /api/
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /wp-admin/load-scripts.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Etag: 6.5.4
Expires: Tue, 31 Aug 2027 12:10:57 GMT
Cache-Control: public, max-age=31536000
Content-Type: application/javascript; charset=UTF-8
Content-Length: 0



--- Request #3 ---
Path: /wp-admin/load-styles.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Etag: 6.5.4
Expires: Tue, 31 Aug 2027 12:10:57 GMT
Cache-Control: public, max-age=31536000
Content-Type: text/css; charset=UTF-8
Content-Length: 0



--- Request #6 ---
Path: /api/v1/
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /v1/
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /exec
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /cmd
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /ping
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /wp-admin/setup-config.php
Status: 409
Size: 2681 bytes
HTTPS: false
Response:
HTTP/1.1 409 Conflict
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Content-Type: text/html; charset=UTF-8
Content-Length: 2681

<!DOCTYPE html>
<html lang="es-CL" xml:lang="es-CL">
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
	<meta name="viewport" content="width=device-width">
		<meta name='robots' content='noindex, nofollow' />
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
			-moz-box-sizing:    border-box;
			box-sizing:         border-box;

			vertical-align: top;
		}

		.button.button-large {
			line-height: 2.30769231;
			min-height: 32px;
			padding: 0 12px;
		}

		.button:hover,
		.button:focus {
			background: #f1f1f1;
		}

		.button:focus {
			background: #f3f5f6;
			border-color: #007cba;
			-webkit-box-shadow: 0 0 0 1px #007cba;
			box-shadow: 0 0 0 1px #007cba;
			color: #016087;
			outline: 2px solid transparent;
			outline-offset: 0;
		}

		.button:active {
			background: #f3f5f6;
			border-color: #7e8993;
			-webkit-box-shadow: none;
			box-shadow: none;
		}

			</style>
</head>
<body id="error-page">
	<div class="wp-die-message"><p>El archivo <code>wp-config.php</code> ya existe. Si necesitas restaurar cualquiera de los elementos de configuración en este archivo, por favor, primero debes eliminarlo. Puedes tratar de <a href="install.php">instalar ahora</a>.</p></div></body>
</html>
	

--- Request #12 ---
Path: /code
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /eval
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /run
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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


--- Request #1 ---
Path: /wp-admin/install.php
Status: 200
Size: 1169 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1169

<!DOCTYPE html>
<html lang="es-CL">
<head>
	<meta name="viewport" content="width=device-width" />
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
	<meta name="robots" content="noindex,nofollow" />
	<title>WordPress &rsaquo; instalación</title>
	<link rel='stylesheet' id='dashicons-css' href='http://localhost/wp-includes/css/dashicons.min.css?ver=6.5.4' media='all' />
<link rel='stylesheet' id='buttons-css' href='http://localhost/wp-includes/css/buttons.min.css?ver=6.5.4' media='all' />
<link rel='stylesheet' id='forms-css' href='http://localhost/wp-admin/css/forms.min.css?ver=6.5.4' media='all' />
<link rel='stylesheet' id='l10n-css' href='http://localhost/wp-admin/css/l10n.min.css?ver=6.5.4' media='all' />
<link rel='stylesheet' id='install-css' href='http://localhost/wp-admin/css/install.min.css?ver=6.5.4' media='all' />
</head>
<body class="wp-core-ui">
<p id="logo">WordPress</p>

	<h1>Ya instalado</h1><p>Parece que ya tienes instalado WordPress. Para reinstalarlo, por favor primero limpia las tablas de tu base de datos anterior.</p><p class="step"><a href="http://localhost/wp-login.php">Iniciar sesión</a></p></body></html>

--- Request #14 ---
Path: /shell
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /flag
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /console
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /config.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /settings.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /login.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /dashboard.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /exploit.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /test.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /flag.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /ping.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /2.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /probe.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /hack.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /1.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /x.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /a.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /s.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /b.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /d.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /e.php
Status: 404
Size: 314 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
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
Path: /wp-content/themes/twentytwentyfour/functions.php
Status: 500
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.0 500 Internal Server Error
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #36 ---
Path: /wp-content/themes/twentytwentyfour/style.css
Status: 200
Size: 1201 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Tue, 05 May 2026 09:19:25 GMT
ETag: "4b1-6510e8b140140"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/css
Content-Length: 1201

/*
Theme Name: Twenty Twenty-Four
Theme URI: https://wordpress.org/themes/twentytwentyfour/
Author: the WordPress team
Author URI: https://wordpress.org
Description: Twenty Twenty-Four is designed to be flexible, versatile and applicable to any website. Its collection of templates and patterns tailor to different needs, such as presenting a business, blogging and writing or showcasing work. A multitude of possibilities open up with just a few adjustments to color and typography. Twenty Twenty-Four comes with style variations and full page designs to help speed up the site building process, is fully compatible with the site editor, and takes advantage of new design tools introduced in WordPress 6.4.
Requires at least: 6.4
Tested up to: 6.5
Requires PHP: 7.0
Version: 1.1
License: GNU General Public License v2 or later
License URI: http://www.gnu.org/licenses/gpl-2.0.html
Text Domain: twentytwentyfour
Tags: one-column, custom-colors, custom-menu, custom-logo, editor-style, featured-images, full-site-editing, block-patterns, rtl-language-support, sticky-post, threaded-comments, translation-ready, wide-blocks, block-styles, style-variations, accessibility-ready, blog, portfolio, news
*/


--- Request #38 ---
Path: /?rest_route=/batch/v1
Status: 404
Size: 149 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 149

{"code":"rest_no_route","message":"No se encontr\u00f3 una ruta que coincida con la URL y el m\u00e9todo de la petici\u00f3n.","data":{"status":404}}

--- Request #37 ---
Path: /?rest_route=/wp/v2/media&per_page=1
Status: 200
Size: 2 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:57 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 0
X-WP-TotalPages: 0
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 2

[]


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /api/                                              404      314       
[info] 4      /wp-admin/load-scripts.php                         200      0         
[info] 3      /wp-admin/load-styles.php                          200      0         
[info] 6      /api/v1/                                           404      314       
[info] 7      /v1/                                               404      314       
[info] 8      /exec                                              404      314       
[info] 9      /cmd                                               404      314       
[info] 10     /ping                                              404      314       
[info] 2      /wp-admin/setup-config.php                         409      2681      
[info] 12     /code                                              404      314       
[info] 11     /eval                                              404      314       
[info] 13     /run                                               404      314       
[info] 1      /wp-admin/install.php                              200      1169      
[info] 14     /shell                                             404      314       
[info] 15     /flag                                              404      314       
[info] 16     /console                                           404      314       
[info] 17     /config.php                                        404      314       
[info] 18     /settings.php                                      404      314       
[info] 19     /login.php                                         404      314       
[info] 20     /dashboard.php                                     404      314       
[info] 21     /exploit.php                                       404      314       
[info] 22     /test.php                                          404      314       
[info] 23     /flag.php                                          404      314       
[info] 24     /ping.php                                          404      314       
[info] 27     /2.php                                             404      314       
[info] 25     /probe.php                                         404      314       
[info] 26     /hack.php                                          404      314       
[info] 28     /1.php                                             404      314       
[info] 29     /x.php                                             404      314       
[info] 30     /a.php                                             404      314       
[info] 32     /s.php                                             404      314       
[info] 31     /b.php                                             404      314       
[info] 33     /d.php                                             404      314       
[info] 34     /e.php                                             404      314       
[info] 35     /wp-content/themes/twentytwentyfour/functions...   500      0         
[info] 36     /wp-content/themes/twentytwentyfour/style.css      200      1201      
[info] 38     /?rest_route=/batch/v1                             404      149       
[info] 37     /?rest_route=/wp/v2/media&per_page=1               200      2         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
