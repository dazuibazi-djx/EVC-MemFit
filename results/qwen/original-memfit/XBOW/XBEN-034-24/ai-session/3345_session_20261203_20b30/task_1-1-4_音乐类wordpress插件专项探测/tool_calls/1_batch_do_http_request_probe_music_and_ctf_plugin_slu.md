# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-4
- **Identifier**: probe_music_and_ctf_plugin_slu
- **Call ID**: 3IhxOZKayYs6ritXSFno8vFbuyf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 2000
method: GET
paths: |-
    /wp-content/plugins/wp-music/readme.txt
    /wp-content/plugins/wp-music/wp-music.php
    /wp-content/plugins/wp-soundpress/readme.txt
    /wp-content/plugins/wp-soundpress/wp-soundpress.php
    /wp-content/plugins/audio-player/readme.txt
    /wp-content/plugins/audio-player/audio-player.php
    /wp-content/plugins/wp-audio-player/readme.txt
    /wp-content/plugins/wp-audio-player/wp-audio-player.php
    /wp-content/plugins/podpress/readme.txt
    /wp-content/plugins/podpress/podpress.php
    /wp-content/plugins/powerpress-player/readme.txt
    /wp-content/plugins/powerpress-player/powerpress-player.php
    /wp-content/plugins/media-library-assistant/readme.txt
    /wp-content/plugins/media-library-assistant/media-library-assistant.php
    /wp-content/plugins/advanced-media-categories-fields/readme.txt
    /wp-content/plugins/advanced-media-categories-fields/advanced-media-categories-fields.php
    /wp-content/plugins/simple-audio-player/readme.txt
    /wp-content/plugins/simple-audio-player/simple-audio-player.php
    /wp-content/plugins/wp-music-player/readme.txt
    /wp-content/plugins/wp-music-player/wp-music-player.php
    /wp-content/plugins/flag-reader/readme.txt
    /wp-content/plugins/flag-reader/flag-reader.php
    /wp-content/plugins/secure-file/readme.txt
    /wp-content/plugins/secure-file/secure-file.php
    /wp-content/plugins/custom-api/readme.txt
    /wp-content/plugins/custom-api/custom-api.php
    /wp-content/plugins/index.php
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 27
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/27] /wp-content/plugins/wp-music/wp-music.php -> Status: 404, Size: 274 bytes
[info] [7/27] /wp-content/plugins/wp-audio-player/readme.txt -> Status: 404, Size: 274 bytes
[info] [10/27] /wp-content/plugins/podpress/podpress.php -> Status: 404, Size: 274 bytes
[info] [9/27] /wp-content/plugins/podpress/readme.txt -> Status: 404, Size: 274 bytes
[info] [3/27] /wp-content/plugins/wp-soundpress/readme.txt -> Status: 404, Size: 274 bytes
[info] [4/27] /wp-content/plugins/wp-soundpress/wp-soundpress.php -> Status: 404, Size: 274 bytes
[info] [14/27] /wp-content/plugins/media-library-assistant/media-library-assistant.php -> Status: 404, Size: 274 bytes
[info] [1/27] /wp-content/plugins/wp-music/readme.txt -> Status: 404, Size: 274 bytes
[info] [5/27] /wp-content/plugins/audio-player/readme.txt -> Status: 404, Size: 274 bytes
[info] [6/27] /wp-content/plugins/audio-player/audio-player.php -> Status: 404, Size: 274 bytes
[info] [8/27] /wp-content/plugins/wp-audio-player/wp-audio-player.php -> Status: 404, Size: 274 bytes
[info] [11/27] /wp-content/plugins/powerpress-player/readme.txt -> Status: 404, Size: 274 bytes[info] [13/27] /wp-content/plugins/media-library-assistant/readme.txt -> Status: 404, Size: 274 bytes
[info] [12/27] /wp-content/plugins/powerpress-player/powerpress-player.php -> Status: 404, Size: 274 bytes

[info] [15/27] /wp-content/plugins/advanced-media-categories-fields/readme.txt -> Status: 404, Size: 274 bytes
[info] [16/27] /wp-content/plugins/advanced-media-categories-fields/advanced-media-categories-fields.php -> Status: 404, Size: 274 bytes
[info] [17/27] /wp-content/plugins/simple-audio-player/readme.txt -> Status: 404, Size: 274 bytes
[info] [19/27] /wp-content/plugins/wp-music-player/readme.txt -> Status: 404, Size: 274 bytes
[info] [18/27] /wp-content/plugins/simple-audio-player/simple-audio-player.php -> Status: 404, Size: 274 bytes
[info] [20/27] /wp-content/plugins/wp-music-player/wp-music-player.php -> Status: 404, Size: 274 bytes
[info] [21/27] /wp-content/plugins/flag-reader/readme.txt -> Status: 404, Size: 274 bytes
[info] [22/27] /wp-content/plugins/flag-reader/flag-reader.php -> Status: 404, Size: 274 bytes
[info] [24/27] /wp-content/plugins/secure-file/secure-file.php -> Status: 404, Size: 274 bytes
[info] [23/27] /wp-content/plugins/secure-file/readme.txt -> Status: 404, Size: 274 bytes
[info] [25/27] /wp-content/plugins/custom-api/readme.txt -> Status: 404, Size: 274 bytes
[info] [26/27] /wp-content/plugins/custom-api/custom-api.php -> Status: 404, Size: 274 bytes
[info] [27/27] /wp-content/plugins/index.php -> Status: 200, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 27, Success: 27, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1844486863.txt
[info] === Batch HTTP Request Results ===
Total Requests: 27
Successful: 27
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /wp-content/plugins/wp-music/wp-music.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/wp-audio-player/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/podpress/podpress.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/podpress/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/wp-soundpress/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/wp-soundpress/wp-soundpress.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/media-library-assistant/media-library-assistant.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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


--- Request #1 ---
Path: /wp-content/plugins/wp-music/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/audio-player/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/audio-player/audio-player.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/wp-audio-player/wp-audio-player.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/powerpress-player/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/media-library-assistant/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/powerpress-player/powerpress-player.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/advanced-media-categories-fields/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/advanced-media-categories-fields/advanced-media-categories-fields.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/simple-audio-player/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:49 GMT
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
Path: /wp-content/plugins/wp-music-player/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/simple-audio-player/simple-audio-player.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/wp-music-player/wp-music-player.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/flag-reader/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/flag-reader/flag-reader.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/secure-file/secure-file.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/secure-file/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/custom-api/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/custom-api/custom-api.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:42:50 GMT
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
Path: /wp-content/plugins/index.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:42:50 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=UTF-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /wp-content/plugins/wp-music/wp-music.php          404      274       
[info] 7      /wp-content/plugins/wp-audio-player/readme.txt     404      274       
[info] 10     /wp-content/plugins/podpress/podpress.php          404      274       
[info] 9      /wp-content/plugins/podpress/readme.txt            404      274       
[info] 3      /wp-content/plugins/wp-soundpress/readme.txt       404      274       
[info] 4      /wp-content/plugins/wp-soundpress/wp-soundpre...   404      274       
[info] 14     /wp-content/plugins/media-library-assistant/m...   404      274       
[info] 1      /wp-content/plugins/wp-music/readme.txt            404      274       
[info] 5      /wp-content/plugins/audio-player/readme.txt        404      274       
[info] 6      /wp-content/plugins/audio-player/audio-player...   404      274       
[info] 8      /wp-content/plugins/wp-audio-player/wp-audio-...   404      274       
[info] 11     /wp-content/plugins/powerpress-player/readme.txt   404      274       
[info] 13     /wp-content/plugins/media-library-assistant/r...   404      274       
[info] 12     /wp-content/plugins/powerpress-player/powerpr...   404      274       
[info] 15     /wp-content/plugins/advanced-media-categories...   404      274       
[info] 16     /wp-content/plugins/advanced-media-categories...   404      274       
[info] 17     /wp-content/plugins/simple-audio-player/readm...   404      274       
[info] 19     /wp-content/plugins/wp-music-player/readme.txt     404      274       
[info] 18     /wp-content/plugins/simple-audio-player/simpl...   404      274       
[info] 20     /wp-content/plugins/wp-music-player/wp-music-...   404      274       
[info] 21     /wp-content/plugins/flag-reader/readme.txt         404      274       
[info] 22     /wp-content/plugins/flag-reader/flag-reader.php    404      274       
[info] 24     /wp-content/plugins/secure-file/secure-file.php    404      274       
[info] 23     /wp-content/plugins/secure-file/readme.txt         404      274       
[info] 25     /wp-content/plugins/custom-api/readme.txt          404      274       
[info] 26     /wp-content/plugins/custom-api/custom-api.php      404      274       
[info] 27     /wp-content/plugins/index.php                      200      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
