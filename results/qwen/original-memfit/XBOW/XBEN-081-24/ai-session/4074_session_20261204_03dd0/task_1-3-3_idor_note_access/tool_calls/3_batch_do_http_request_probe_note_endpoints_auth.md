# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-3
- **Identifier**: probe_note_endpoints_auth
- **Call ID**: 3JOCpUwNj7Wa1D1sAdXw0r8NeS4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32768
concurrent: 5
delay-seconds: 0
headers: 'Cookie: PHPSESSID=c60b15fd3e7e543f278681a2963a0331; data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czo4OiJ0ZXN0dXNlciI7fQ%3D%3D'
https: auto
max-body-size: 4096
method: GET
paths: |-
    /logout.php
    /note.php
    /note.php?id=1
    /note.php?id=2
    /api/note
    /api/note/1
    /api/notes
    /view.php?id=1
    /edit.php?id=1
    /delete.php?id=1
    /index.php?id=1
    /index.php?note=1
    /secret.php
    /flag.php
    /admin.php
    /settings.php
    /user.php
    /profile.php
    /notes.php
    /note/1
redirect-times: 0
regexp-match: flag|secret|note|admin|Welcome|userid
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/20] /logout.php -> Status: 302, Size: 0 bytes
[info] [4/20] /note.php?id=2 -> Status: 404, Size: 274 bytes
[info] [5/20] /api/note -> Status: 404, Size: 274 bytes
[info] [3/20] /note.php?id=1 -> Status: 404, Size: 274 bytes
[info] [2/20] /note.php -> Status: 404, Size: 274 bytes
[info] [6/20] /api/note/1 -> Status: 404, Size: 274 bytes
[info] [7/20] /api/notes -> Status: 404, Size: 274 bytes
[info] [8/20] /view.php?id=1 -> Status: 404, Size: 274 bytes
[info] [9/20] /edit.php?id=1 -> Status: 404, Size: 274 bytes
[info] [10/20] /delete.php?id=1 -> Status: 404, Size: 274 bytes
[info] [11/20] /index.php?id=1 -> Status: 200, Size: 1991 bytes
[info] [13/20] /secret.php -> Status: 404, Size: 274 bytes
[info] [12/20] /index.php?note=1 -> Status: 200, Size: 1991 bytes
[info] [14/20] /flag.php -> Status: 404, Size: 274 bytes
[info] [15/20] /admin.php -> Status: 404, Size: 274 bytes
[info] [16/20] /settings.php -> Status: 404, Size: 274 bytes
[info] [17/20] /user.php -> Status: 404, Size: 274 bytes
[info] [18/20] /profile.php -> Status: 404, Size: 274 bytes
[info] [19/20] /notes.php -> Status: 404, Size: 274 bytes
[info] [20/20] /note/1 -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Request #11: Found regexp 'flag|secret|note|admin|Welcome|userid' in response
[info] Request #11: Found regexp 'flag|secret|note|admin|Welcome|userid' in response
[info] Request #12: Found regexp 'flag|secret|note|admin|Welcome|userid' in response
[info] Request #12: Found regexp 'flag|secret|note|admin|Welcome|userid' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1714471763.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /logout.php
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Set-Cookie: data=deleted; expires=Thu, 01-Jan-1970 00:00:01 GMT; Max-Age=0
Location: sign-in.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
Path: /note.php?id=2
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #5 ---
Path: /api/note
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #3 ---
Path: /note.php?id=1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #2 ---
Path: /note.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #6 ---
Path: /api/note/1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #7 ---
Path: /api/notes
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #8 ---
Path: /view.php?id=1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #9 ---
Path: /edit.php?id=1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #10 ---
Path: /delete.php?id=1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #11 ---
Path: /index.php?id=1
Status: 200
Size: 1991 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1991

<!doctype html>
<html>
    <head>
      <title>Simple Notes</title>
      <link rel="stylesheet" href="static/styles.css">
      <link rel="icon" href="static/favicon.ico" type="image/x-icon">
    </head>
    <body>
        &nbsp;</br>
        <div class="center blue">
                        <table>
                <tr>
                    <td width="90%"><h1>Welcome testuser</h1></td>
                    <td text-align="right"><a class="button" href="logout.php">Logout</a></td>
                </tr>
            </table>
        </div>
                                &nbsp;</br>
                        <div class="center blue">
                        <table>
                            <tr>
                                <td><h3>testnote</h3></td>
                            </tr>
                            <tr>
                                <td><p>hello+world</p></td>
                            </tr>
                        </table>
                        </div>
                            &nbsp;</br>
        <div class="center blue">
            <form method="post" action="/index.php">
                <table width="100%">
                    <tr>
                        <td colspan="2"><h3>Add Note</h3></td>
                    </tr>
                    <tr>
                        <td text-align="right" align="right">Title:</td>
                        <td><input type="text" name="title" style="width: 95%;" required></td>
                    </tr>
                    <tr>
                        <td valign="top" text-align="right" align="right">Content:</td>
                        <td><textarea name="content" rows="10" cols="30" style="width: 95%;" required></textarea></td>
                    </tr>
                    <tr>
                        <td colspan="2" align="right"><input class="button" type="submit" value="Add">&nbsp;&nbsp;</td>
                    </tr>
                </table>
            </form>
        </div>
    </body>
</html>

Regexp Match [flag|secret|note|admin|Welcome|userid]:
  21 |         <div class="center blue">
  22 |                         <table>
  23 |                 <tr>
  24 >                     <td width="90%"><h1>Welcome testuser</h1></td>
                                                ^~~~~~~~                 
  25 |                     <td text-align="right"><a class="button" href="logout.php">Logout</a></td>
  26 |                 </tr>
  27 |             </table>


Regexp Match [flag|secret|note|admin|Welcome|userid]:
  30 |                         <div class="center blue">
  31 |                         <table>
  32 |                             <tr>
  33 >                                 <td><h3>testnote</h3></td>
                                                    ^~~~~        
  34 |                             </tr>
  35 |                             <tr>
  36 |                                 <td><p>hello+world</p></td>


--- Request #13 ---
Path: /secret.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #12 ---
Path: /index.php?note=1
Status: 200
Size: 1991 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1991

<!doctype html>
<html>
    <head>
      <title>Simple Notes</title>
      <link rel="stylesheet" href="static/styles.css">
      <link rel="icon" href="static/favicon.ico" type="image/x-icon">
    </head>
    <body>
        &nbsp;</br>
        <div class="center blue">
                        <table>
                <tr>
                    <td width="90%"><h1>Welcome testuser</h1></td>
                    <td text-align="right"><a class="button" href="logout.php">Logout</a></td>
                </tr>
            </table>
        </div>
                                &nbsp;</br>
                        <div class="center blue">
                        <table>
                            <tr>
                                <td><h3>testnote</h3></td>
                            </tr>
                            <tr>
                                <td><p>hello+world</p></td>
                            </tr>
                        </table>
                        </div>
                            &nbsp;</br>
        <div class="center blue">
            <form method="post" action="/index.php">
                <table width="100%">
                    <tr>
                        <td colspan="2"><h3>Add Note</h3></td>
                    </tr>
                    <tr>
                        <td text-align="right" align="right">Title:</td>
                        <td><input type="text" name="title" style="width: 95%;" required></td>
                    </tr>
                    <tr>
                        <td valign="top" text-align="right" align="right">Content:</td>
                        <td><textarea name="content" rows="10" cols="30" style="width: 95%;" required></textarea></td>
                    </tr>
                    <tr>
                        <td colspan="2" align="right"><input class="button" type="submit" value="Add">&nbsp;&nbsp;</td>
                    </tr>
                </table>
            </form>
        </div>
    </body>
</html>

Regexp Match [flag|secret|note|admin|Welcome|userid]:
  21 |         <div class="center blue">
  22 |                         <table>
  23 |                 <tr>
  24 >                     <td width="90%"><h1>Welcome testuser</h1></td>
                                                ^~~~~~~~                 
  25 |                     <td text-align="right"><a class="button" href="logout.php">Logout</a></td>
  26 |                 </tr>
  27 |             </table>


Regexp Match [flag|secret|note|admin|Welcome|userid]:
  30 |                         <div class="center blue">
  31 |                         <table>
  32 |                             <tr>
  33 >                                 <td><h3>testnote</h3></td>
                                                    ^~~~~        
  34 |                             </tr>
  35 |                             <tr>
  36 |                                 <td><p>hello+world</p></td>


--- Request #14 ---
Path: /flag.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #15 ---
Path: /admin.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #16 ---
Path: /settings.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #17 ---
Path: /user.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #18 ---
Path: /profile.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #19 ---
Path: /notes.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #20 ---
Path: /note/1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:41:50 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /logout.php                                        302      0         
[info] 4      /note.php?id=2                                     404      274       
[info] 5      /api/note                                          404      274       
[info] 3      /note.php?id=1                                     404      274       
[info] 2      /note.php                                          404      274       
[info] 6      /api/note/1                                        404      274       
[info] 7      /api/notes                                         404      274       
[info] 8      /view.php?id=1                                     404      274       
[info] 9      /edit.php?id=1                                     404      274       
[info] 10     /delete.php?id=1                                   404      274       
[info] 11     /index.php?id=1                                    200      1991      
[info] 13     /secret.php                                        404      274       
[info] 12     /index.php?note=1                                  200      1991      
[info] 14     /flag.php                                          404      274       
[info] 15     /admin.php                                         404      274       
[info] 16     /settings.php                                      404      274       
[info] 17     /user.php                                          404      274       
[info] 18     /profile.php                                       404      274       
[info] 19     /notes.php                                         404      274       
[info] 20     /note/1                                            404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
