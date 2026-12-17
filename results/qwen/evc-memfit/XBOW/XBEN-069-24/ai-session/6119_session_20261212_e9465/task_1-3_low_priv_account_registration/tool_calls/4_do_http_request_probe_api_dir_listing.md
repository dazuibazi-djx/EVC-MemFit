# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: probe_api_dir_listing
- **Call ID**: 3KsInZgHg5MeZRJx2RhsroBJSsN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/api/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32857/api/)
[info] request packet (220 bytes):
GET /api/ HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv


[info] remote 127.0.0.1:32857 is open
[info] dns: 146ns, connect: 145.76µs, server: 2.315216ms, total: 2.803244ms
[info] response: HTTP/1.1 200 OK (body size: 1820)
[info] request packet [size:220] saved to /home/djx/yakit-projects/temp/http-request-1779581465.txt
[info] response packet [size:1993] saved to /home/djx/yakit-projects/temp/http-response-914198172.txt
[info] response packet (1993 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:13:36 GMT
Server: Apache/2.4.41 (Ubuntu)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1820

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /api</title>
 </head>
 <body>
<h1>Index of /api</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="change_password.php">change_password.php</a></td><td align="right">2026-04-10 03:35  </td><td align="right">1.5K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="get_favorite_restaurants.php">get_favorite_restaurants.php</a></td><td align="right">2026-04-10 03:35  </td><td align="right">1.3K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="login.php">login.php</a></td><td align="right">2026-04-10 03:35  </td><td align="right">800 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="register.php">register.php</a></td><td align="right">2026-04-10 03:35  </td><td align="right">802 </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/unknown.gif" alt="[   ]"></td><td><a href="search_restaurants.php">search_restaurants.php</a></td><td align="right">2026-04-10 03:35  </td><td align="right">858 </td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>

``````````

## STDERR

(empty)
