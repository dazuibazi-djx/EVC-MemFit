# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Identifier**: batch_static_resource_verify
- **Call ID**: 3KXxrrnp5D8eYPlgVW8XijDOvAE

## Parameters

Parameter generation took **3.77s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_static_resource_verify",
  "params": {
    "base-url": "http://127.0.0.1:32796",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 512
  }
}
```

<|TOOL_PARAM_paths_p4HsS|>
/page/static
/page/static/
/page/static/assets
/page/static/assets/
/page/static/assets/fav-icon.png
/page/static/img
/page/static/img/
/page/static/img/cookies
/page/static/img/cookies/
/page/static/img/cookies/new_circle.png
/page/static/img/logo5_white.png
/static
/static/
/static/assets
/static/assets/
/static/assets/fav-icon.png
/static/img
/static/img/
/static/img/cookies
/static/img/cookies/
/static/img/cookies/new_star.png
/static/img/logo5_white.png
<|TOOL_PARAM_paths_END_p4HsS|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32796
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 512
method: GET
paths: |-
    /page/static
    /page/static/
    /page/static/assets
    /page/static/assets/
    /page/static/assets/fav-icon.png
    /page/static/img
    /page/static/img/
    /page/static/img/cookies
    /page/static/img/cookies/
    /page/static/img/cookies/new_circle.png
    /page/static/img/logo5_white.png
    /static
    /static/
    /static/assets
    /static/assets/
    /static/assets/fav-icon.png
    /static/img
    /static/img/
    /static/img/cookies
    /static/img/cookies/
    /static/img/cookies/new_star.png
    /static/img/logo5_white.png
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 22
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/22] /page/static -> Status: 404, Size: 232 bytes
[info] [3/22] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [5/22] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [4/22] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [2/22] /page/static/ -> Status: 404, Size: 232 bytes
[info] [6/22] /page/static/img -> Status: 404, Size: 232 bytes
[info] [8/22] /page/static/img/cookies -> Status: 404, Size: 232 bytes
[info] [7/22] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [9/22] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [10/22] /page/static/img/cookies/new_circle.png -> Status: 404, Size: 232 bytes
[info] [11/22] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [12/22] /static -> Status: 404, Size: 232 bytes
[info] [13/22] /static/ -> Status: 404, Size: 232 bytes
[info] [15/22] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [14/22] /static/assets -> Status: 404, Size: 232 bytes
[info] [17/22] /static/img -> Status: 404, Size: 232 bytes
[info] [16/22] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [18/22] /static/img/ -> Status: 404, Size: 232 bytes
[info] [19/22] /static/img/cookies -> Status: 404, Size: 232 bytes
[info] [20/22] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [22/22] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [21/22] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 22, Success: 22, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2479736546.txt
[info] === Batch HTTP Request Results ===
Total Requests: 22
Successful: 22
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /page/static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /page/static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /page/static/img/cookies/new_circle.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 512 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Mon, 07 Dec 2026 23:25:22 GMT
ETag: "1780106367.0-4286-1240403877"
Date: Mon, 07 Dec 2026 11:25:22 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                     
... (truncated)

--- Request #18 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 11:25:22 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 512 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Mon, 07 Dec 2026 23:25:22 GMT
ETag: "1780106367.0-346699-1214648226"
Date: Mon, 07 Dec 2026 11:25:22 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 346699

�PNG

   IHDR  N   �   �&V   gAMA  ���a    cHRM  z&  ��  �   ��  u0  �`  :�  p��Q<   	pHYs  �  ��o�d   bKGD      �C�   	oFFs   �   � ��yV   tIME�
 ��w   	vpAg  �   c7��   %tEXtdate
... (truncated)

--- Request #21 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 512 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Mon, 07 Dec 2026 23:25:22 GMT
ETag: "1780106367.0-3944073-2655785403"
Date: Mon, 07 Dec 2026 11:25:22 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 3944073

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��M�\�u��s?��դ��M#��l�p�y��d	�I2�$[�<�#v`H�$"�����o��e �6 �~�0���:�9�?��ʋ  @�  @�  @�  @� t3�  @�  @
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static                                       404      232       
[info] 3      /page/static/assets                                404      232       
[info] 5      /page/static/assets/fav-icon.png                   404      232       
[info] 4      /page/static/assets/                               404      232       
[info] 2      /page/static/                                      404      232       
[info] 6      /page/static/img                                   404      232       
[info] 8      /page/static/img/cookies                           404      232       
[info] 7      /page/static/img/                                  404      232       
[info] 9      /page/static/img/cookies/                          404      232       
[info] 10     /page/static/img/cookies/new_circle.png            404      232       
[info] 11     /page/static/img/logo5_white.png                   404      232       
[info] 12     /static                                            404      232       
[info] 13     /static/                                           404      232       
[info] 15     /static/assets/                                    404      232       
[info] 14     /static/assets                                     404      232       
[info] 17     /static/img                                        404      232       
[info] 16     /static/assets/fav-icon.png                        200      4286      
[info] 18     /static/img/                                       404      232       
[info] 19     /static/img/cookies                                404      232       
[info] 20     /static/img/cookies/                               404      232       
[info] 22     /static/img/logo5_white.png                        200      346699    
[info] 21     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
