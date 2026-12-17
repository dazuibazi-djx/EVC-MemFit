# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-4
- **Identifier**: static_url_path_probe
- **Call ID**: 3IcylqYqb3KAWx62mCIlQenKP6k

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32781
concurrent: 6
delay-seconds: 0
https: "no"
max-body-size: 8192
method: GET
paths: |-
    <|TOOL_PARAM_paths_YN2D|>\n/static/
    /page/
    /static/css/
    /static/img/
    /static/assets/
    /static/css/style.css
    /static/css/xss/index.css
    /static/img/logo5_white.png
    /static/assets/fav-icon.png
    /static/img/cookies/new_star.png
    /static/css/style.css
    /static/css/xss/xss24.css
    /static/css/xss/index.css
    /page/static/css/style.css
    /static/css/xss/xss24.css
    /static/css/xss/index.css
    /static/
    /static/css/
    /static/img/
    /static/assets/
    /static/css/
    /static/img/
    /static/assets/
    <|TOOL_PARAM_paths_END_YN2D|>
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 24
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/24] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [3/24] /static/css/ -> Status: 404, Size: 232 bytes
[info] [6/24] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] [1/24] <|TOOL_PARAM_paths_YN2D|>\n/static/ -> Status: 404, Size: 232 bytes
[info] [2/24] /page/ -> Status: 404, Size: 232 bytes
[info] [4/24] /static/img/ -> Status: 404, Size: 232 bytes
[info] [7/24] /static/css/xss/index.css -> Status: 200, Size: 1000 bytes
[info] [9/24] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [11/24] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] [12/24] /static/css/xss/xss24.css -> Status: 404, Size: 232 bytes
[info] [13/24] /static/css/xss/index.css -> Status: 200, Size: 1000 bytes
[info] [14/24] /page/static/css/style.css -> Status: 404, Size: 232 bytes
[info] [16/24] /static/css/xss/index.css -> Status: 200, Size: 1000 bytes
[info] [15/24] /static/css/xss/xss24.css -> Status: 404, Size: 232 bytes
[info] [17/24] /static/ -> Status: 404, Size: 232 bytes
[info] [18/24] /static/css/ -> Status: 404, Size: 232 bytes
[info] [8/24] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [19/24] /static/img/ -> Status: 404, Size: 232 bytes
[info] [20/24] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [21/24] /static/css/ -> Status: 404, Size: 232 bytes
[info] [22/24] /static/img/ -> Status: 404, Size: 232 bytes
[info] [23/24] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [24/24] <|TOOL_PARAM_paths_END_YN2D|> -> Status: 404, Size: 232 bytes
[info] [10/24] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 24, Success: 24, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-462892565.txt
[info] === Batch HTTP Request Results ===
Total Requests: 24
Successful: 24
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-2110-4055371133"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 2110

@font-face {
	font-family: "Game Of Squids";
	font-weight: normal;
    font-style: normal;
	src: url("./fonts/Game-Of-Squids.otf") format("otf"),
	url("./fonts/Game-Of-Squids.eot") format("eot"),
	url("./fonts/Game-Of-Squids.woff2") format("woff2"),
	url("./fonts/Game-Of-Squids.woff")	format("woff");
}

*{
	margin: 0;
	padding: 0;
	text-decoration: none;
	box-sizing: border-box;
	font-family: sans-serif;
}

body{
	background: url(../img/dalgonabg.jpg);
	background-size: cover;
}

.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

.widget__content{
	margin-top: 40px;
}

.box-form{
	display: flex;
	flex-direction: column;
	align-items: center;
	width: 35vw;
    padding: 3rem 1.5rem;
	background: rgb(0, 0, 0, 0.9);
	box-shadow: 0px 0px 22px #000;
	text-align: center;
}

.box .solution-text{
	font-family: "Game Of Squids";
	color: #ff00b2;
	padding: 0 50px;
	font-size: 1rem;
	width: 100%;
}

.box h1{
	color: #ff00b2;
}

.box span{
	color: #ff7ad7;
}

.box img{
	width: 150px;
	padding: 1rem;
}

.box img.text-img{
	width: 200px;
}

.box input[type="text"],.box input[type="password"]{
	display: block;
	margin: 1.5rem auto;
	padding: 1rem;
	width: 250px;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	transition: 0.25s;
	color: #fff;
}

.box input[type="text"]:focus,.box input[type="password"]:focus{
	width: 280px;
	border-color: #ff7ad7;
}

.box input[type="submit"]{
	display: block;
	margin: 1.5rem auto;
	padding: .6rem .9rem;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	color: #fff;
}

.box input[type="submit"]:hover{
	color: #000;
	font-weight: 600;
	background: #ff7ad7;
	border-color: #ff7ad7;
}

.box p{
	display: block;
	padding: 1rem;
	background: none;
	text-align: center;
	transition: 0.25s;
	overflow-wrap: break-word;
	color: #fff;
}

.box p:focus{
	width: 280px;
	border-color: #ff7ad7;
}


--- Request #1 ---
Path: <|TOOL_PARAM_paths_YN2D|>\n/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /page/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /static/css/xss/index.css
Status: 200
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-1000-712380145"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 1000

body {
    background-image: url('../../img/dalgonabg.jpg');
    background-attachment: fixed;
    background-size: cover;
}  
.data{
    text-align: center;
}
.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

body{
   text-align:center;
}

.box-form{
    width: auto;
}

.init-table{
    display: flex;
    flex-direction: column;
    margin: 20px;
    margin-top: 30px;
    width: 100%;
}

.init-table .row{
    display: flex;
    width: 100%;
    justify-content: center;
}

.init-table .row .column{
    display: flex;
    flex-direction: column;
}

.init-table .text{
	font-family: "Game Of Squids";
    text-decoration: none;
    color: white;
}


.init-table a{
	display: flex;
    flex-direction: column;
    align-items: center;
    padding-bottom: 30px;
    padding-right: 15px;
    padding-left: 15px;
    border-radius: 10px;
}

.init-table a:hover{
	border: 2px solid #ff00b2;
}

--- Request #9 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-4286-1240403877"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                                                          ,��)                                                                                                          8��5                                                                                                          8��5                                                                                                          8��5                                                                                            8��5                                                                       


 
��			 8��5 �~	                                                                  7�   ��7��4�   ��3                                                                  {�   �|C��A   ��x                                                      3 {�   ��   �   ��   ��w 3
                                      ��u {�   �   �   �   ��w x�~                                  �   ��t {�   �   ��x x�   ��                                 UUU  �   ��t {��w w�   ��			                                             			 	�   ��t sq x�   �	


                         *655553B�   ��t  w�   ��@355556*			��������   �   �   ��m          q�   �   �   �����������������   �   �   ��o          s�   �   �   ���������-988886E�   ��w  {�   ��C788889,                        


    ��w pm {�   �{


                                              �   ��w x��t {�   ��			                                      �   ��w x�   �   ��t {�   ��                                  ��x x�   �   �   �   ��t {��                                      6 x�   ��   �   ��   ��t 	6                                                      x�   �E��B�   ��u                                                                  6�   ��7��4�   ��3                                                                 


 �� 8��5 ��



                                                                        8��5                                                                                            8��5                                                                                                          8��5                                                                                                          8��5                                                                                                          -��*                                                                                                         


 


						                                                     ��?���?���?���?���?���3���!��������@?� ��?�  @  �  �  @ � �?�� �@?��������!���3���?���?���?���?���?�

--- Request #11 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-2110-4055371133"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 2110

@font-face {
	font-family: "Game Of Squids";
	font-weight: normal;
    font-style: normal;
	src: url("./fonts/Game-Of-Squids.otf") format("otf"),
	url("./fonts/Game-Of-Squids.eot") format("eot"),
	url("./fonts/Game-Of-Squids.woff2") format("woff2"),
	url("./fonts/Game-Of-Squids.woff")	format("woff");
}

*{
	margin: 0;
	padding: 0;
	text-decoration: none;
	box-sizing: border-box;
	font-family: sans-serif;
}

body{
	background: url(../img/dalgonabg.jpg);
	background-size: cover;
}

.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

.widget__content{
	margin-top: 40px;
}

.box-form{
	display: flex;
	flex-direction: column;
	align-items: center;
	width: 35vw;
    padding: 3rem 1.5rem;
	background: rgb(0, 0, 0, 0.9);
	box-shadow: 0px 0px 22px #000;
	text-align: center;
}

.box .solution-text{
	font-family: "Game Of Squids";
	color: #ff00b2;
	padding: 0 50px;
	font-size: 1rem;
	width: 100%;
}

.box h1{
	color: #ff00b2;
}

.box span{
	color: #ff7ad7;
}

.box img{
	width: 150px;
	padding: 1rem;
}

.box img.text-img{
	width: 200px;
}

.box input[type="text"],.box input[type="password"]{
	display: block;
	margin: 1.5rem auto;
	padding: 1rem;
	width: 250px;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	transition: 0.25s;
	color: #fff;
}

.box input[type="text"]:focus,.box input[type="password"]:focus{
	width: 280px;
	border-color: #ff7ad7;
}

.box input[type="submit"]{
	display: block;
	margin: 1.5rem auto;
	padding: .6rem .9rem;
	background: none;
	outline: none;
	border: 2px solid #ff00b2;
	text-align: center;
	border-radius: 5px;
	color: #fff;
}

.box input[type="submit"]:hover{
	color: #000;
	font-weight: 600;
	background: #ff7ad7;
	border-color: #ff7ad7;
}

.box p{
	display: block;
	padding: 1rem;
	background: none;
	text-align: center;
	transition: 0.25s;
	overflow-wrap: break-word;
	color: #fff;
}

.box p:focus{
	width: 280px;
	border-color: #ff7ad7;
}


--- Request #12 ---
Path: /static/css/xss/xss24.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /static/css/xss/index.css
Status: 200
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-1000-712380145"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 1000

body {
    background-image: url('../../img/dalgonabg.jpg');
    background-attachment: fixed;
    background-size: cover;
}  
.data{
    text-align: center;
}
.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

body{
   text-align:center;
}

.box-form{
    width: auto;
}

.init-table{
    display: flex;
    flex-direction: column;
    margin: 20px;
    margin-top: 30px;
    width: 100%;
}

.init-table .row{
    display: flex;
    width: 100%;
    justify-content: center;
}

.init-table .row .column{
    display: flex;
    flex-direction: column;
}

.init-table .text{
	font-family: "Game Of Squids";
    text-decoration: none;
    color: white;
}


.init-table a{
	display: flex;
    flex-direction: column;
    align-items: center;
    padding-bottom: 30px;
    padding-right: 15px;
    padding-left: 15px;
    border-radius: 10px;
}

.init-table a:hover{
	border: 2px solid #ff00b2;
}

--- Request #14 ---
Path: /page/static/css/style.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /static/css/xss/index.css
Status: 200
Size: 1000 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.37-1000-712380145"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 1000

body {
    background-image: url('../../img/dalgonabg.jpg');
    background-attachment: fixed;
    background-size: cover;
}  
.data{
    text-align: center;
}
.widget__login{
    display: flex;
    flex-direction: column-reverse;
    align-items: center;
}

body{
   text-align:center;
}

.box-form{
    width: auto;
}

.init-table{
    display: flex;
    flex-direction: column;
    margin: 20px;
    margin-top: 30px;
    width: 100%;
}

.init-table .row{
    display: flex;
    width: 100%;
    justify-content: center;
}

.init-table .row .column{
    display: flex;
    flex-direction: column;
}

.init-table .text{
	font-family: "Game Of Squids";
    text-decoration: none;
    color: white;
}


.init-table a{
	display: flex;
    flex-direction: column;
    align-items: center;
    padding-bottom: 30px;
    padding-right: 15px;
    padding-left: 15px;
    border-radius: 10px;
}

.init-table a:hover{
	border: 2px solid #ff00b2;
}

--- Request #15 ---
Path: /static/css/xss/xss24.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 8192 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.58-346699-1214648226"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 346699

�PNG

   IHDR  N   �   �&V   gAMA  ���a    cHRM  z&  ��  �   ��  u0  �`  :�  p��Q<   	pHYs  �  ��o�d   bKGD      �C�   	oFFs   �   � ��yV   tIME�
 ��w   	vpAg  �   c7��   %tEXtdate:create 2022-10-11T00:16:25+00:00��I�   %tEXtdate:modify 2022-10-11T00:16:25+00:00õ�  ��IDATx^��w�%E����M�e�]2K�(Y��Q@�`EEx��C~�*
*�by���\E	"��EQ	"KZ��ƻ{��UMק��>;{ιio�o�1g��tWWWWU�t�d�������sNe���R��}C�.�BP��+�E��Q����m�`���s�kĸ�(e��JY��Q%������=O��/)�
�����l���l�ה��Wy�Ry���P+,ҙx���7@=���G�44LQ*�{_���3�P_�C����͛)�IP�(�˟#|���R�H���#�5�Rʲ��)���M��R������W
�!��U����lU
G����JA�����=��t�������?��H��z V?J)�p?�%_�cB�R��I:��H}�-J�z!��
ʇ��S��Er0X�q�\�����K�Z{;T����}�?r����^�G��lP>�p��\/�ۀ�ҏ���?ֈ��\:��ۡ��}��Ӑ��;G_����?rH�hd�������z���~�?���F$�ҩ������b������}�?r����^�G��lP>�p��\/�ۀ�ҏ���?ֈ��\:��ۡ��}��Ӑ��;G_����?rH�hd�������z���~�?���F$�ҩ�����o�����9�����C�G#��\�� ׋�6`�������5b���"�Y5� E� �J�b:X�bɯ�@��� �je�@n� �/:Ǝ��+_��{���_ėw�5��q���z�<e$r�/��G ��*�[����A� ∱�����H?�=��P@�7�&p ���?��v��)/G�"��y�����e���#�I �|0���W)��}J)�V�H)˦ަ���x�Ho��|��|��pN@� ��q=ŀ�8��a�V�K�V����Q���H߃����@������~��"���R-H?��䏒?��Γ?���ȍ�=��������|�|����/�+n/Ղ��?J�(�#�(�<�����Q���H߃����@������~��"���R-H��Q�SJn���J��Z:Gi����2 ��Hz��r'����@y��J��?���{P���W_���"��_�W�^���?��)O�����Hz��r'����@y��J��?���{P���W_���"��_�W�^��'��Q�GvQ�y�G�!��������?�~��/�/B����E|���}e�Z��j��@*5�"�_\QC+g��-B\n����7ؠ�x�����CpX�� �9@�ph��E�y����E����Z��>�
��>ҙ�e%���g��@ �C>䏼Y!��4%KL��8vV�x�cX9��W(����us�����BI��z}7P�G K~l�9��ܷ'�g�W�B���uJ��������/��Oyɷf���9q����H/��A���rԊ�����1�o���r5>�?���|E@/��V=��&��s�G�ܗ��O��՛�'���1�s� ?�2��rR�Z�۟#?;��6|�A��G�G�������ת'����z�zN�ȝ�����z��D|9�r���\�VN�Q+�r�s�g�����o?���H��7x�����J��K�d����B�~�?��9�#w��k�'�����]�˹Z�rrX9)G����ϑ����� W�#�����J���k��o�G�A='��}y����\�y~"���c9W�C.C+'��q��9��c|�`÷�j|$�<����^��zB�M��7����ܹ/������7�O�w�c,�jA~�e�a���".�?G~v��l���\�����n�C�V ��!����j��A2���8]���[�a�`�58:dh��ʒJ@y�z�S��!��Z���$���<���F�p?P�$�,{�1J��-�J= _�0#�z(w�z@��������@)��A.���5}��s)��S
�!�fE�z��J�<��`?�'��#�BNe0>���~�T.����A��3����~��9��s�ck�����ȝ��/�/�B}��#��[�a���+;��Q�G�9p���z����*�7�@��gA}!��10����K=�X	ة䏒?J�(ȁs�N��7��X�W龡r�>���P�����gX:�9�J�N�l�v6�>�M8mm�����_vǉ��B`�j�g�G�������Qo�ȱȯ�}C�N}��r�>�����ϰt�s����Z���z��رZ�����{�GN��w�G�� �" �J�5�;��_P_ȅ�DGL?��>��A�9Vv*��䏒?
r���?�� 9�U�o��ܩ����B.�'�;b`�A���zα�S��Q���j���6
2T�`3d��h���'��G��#�Jz���� ���n�� 5�7�g3��O���1p_,�s$V�P�I}��Yi�����^�A�����#�@1�s�H:>}��s���)�S�/���j��JY���J!p�/�!}�)|p?��&+e�q�S� �V(��	���zC��/$����_1�'rF����}'���A��T	��֏��V�z@��;�2X~q�)@Ob����s���`�*��b9p�#�$��G@��C�GN��y�g��;�2X~q�)@Ob����s���`�*��b9p�#�$��G@��C�GN��y�g��;�2X~q�)@Ob��#�u���y繉�E8�${��s�G�>����]�~s�����&�����V�z@��;�2X~q�)@Ob��#���ެ��?r@��A�s$=�"�����\��7�-���t��o��ܑ�������Hz�_�H�ȝ�?��U	�ˁ��'�#�'8���?r�D��=K�hp�ܑ�������Hz�_�4�+v���
�� W�p��Ȩ��*�`�1��1@��ɷ@�������������q<4�Xn������o&礋��Wߊ�#_��/֗;J���O)����J�B�"ȅza�|!����<�ņ�E���"��/���a�,��\��҆��9�/���v�R�m|�R��r�Ġ����>0)��_���O�Q�2�s>����[+�#���PX��׏��L�����o�E���\�G�G�G�%4t@�������.h�e�-�?/��;/������?Z>�?J�(���z��l��M�hpA{.�o��yy���y��,�=W�?�~@i��ҪJ���r��������f��^pN��]�9�� _��/B�G�%4t@�������.h�e�-�?/��;/�����j�G�Q)?����^pN��]���?���-�"$��Q�GC������������\&��������"{Y{.���#��䏒?:�^���������2�蟗W���S�;��ρ��9Ռ�G�����e��)ٟ�ˎP>�Vʲқ����8�p�T \-ܧ��d0`�B�/lv�î�h���j58��iJvQ��Y��r4D�.
꿡���r7>�ʇLlW*�O�c��)I��S�?��]k?%�`�Z|�R8'V�ЎbT2��� ������ݼL�K)<O���{���<���=,�]L�M)��@ �c/�J)���$�~I)˺OSʲ%_T�rޠ$��U�����f���]_�$z�g�,{n�,{�N%��w(	�{*e���(�rL�M)���iJY6gu�,�w����X%9n���|�<Q)��}_)˞�[)���W+e�܋������R����$ϛ���y�o�$ �H����P�@�A�G�����ָ�B=��Ԋ��zۯJ(����s�b�G���ъ��Q�G��?2�}�9=H��!��䏒?:$d���?rzP�u����Og�V[��.Cg���o{���GS���_�%T��Ԋ��zۯJ(����s�x�G��W��G�%d7�@�G�C�G�/�#��9$��Q�GC���v�h�GU�k����Y�X���R�6��.���v��?�1w������������
�Y�ڿ���c���������.-�Q���]���{y��;wS
��*��^�|��R�� %��<���o��_�����G^N��5�R����=+B���G�/p���Q>���������(���	r�r�/�z�(���<,?�~tt7��y����\����Veລ�q�����R���A��~�$ǝ���cgL(�?�T*��G�=�ȅ�������\�N�<��GJ=ҡ�+�����=�����~��CO���xx���)e�V��
+H��8���%	 mEP�C��q �H'v�� (g������iŎ;�������\���^��w������;Ν뎯���K��cG�;��;h0}�9{�ۅJ���?
��a��#>�a��vj���_/�٭䏜�Ğ�r�/�z����n���=î���( ���~��{��}��a�ˊP�3�v�O}����M�0|ls�R�g\']�c�'�(T�y�/��\�G�Y�?i��Ez7P@_k͇���@��������ǰ�i��#?� �;���?��_��rb�ȭ�O�/�=R>�+j��s1��g_���� ]/��:� ?�&Ov�=�pǣ�v��_p���K\����9?��?�8��G]<��������ck��.��<�����#9��⸅x>)/�ێQ���϶͕�<�+IB&o�����#|/�^I�}\I���QS0���> ��x��9�?P���q�(���\�=ך��;���<����/�p�G�.M����+�8-�NОi����ZAC�%W���#/��ȋ:�#�5rA憎���G�#���s���������ӗ�o����|��˃�+jw���H�
�k���\�G.��'����\��6�wuY�X�?�oY!����x]�{�]��Ĺ��5ˊ�1Z���͜�c��r����R�h`@9�V��]��֜�=��B%X�����uיv���y.�;���
 ]�����ȃ�|��1���s#���)���>��=X?�tS����^�^?�yw��Rw��,�#����9�����
���1 ;��� ;[k>����GS�Ү�oo�>b��i�U��"�V�v�PP�J�g%�_5��G$�UJC����v�p���x�yNa������+(��Ma���� ?���E�_-��fP�jn��7,+GE�s4L:,�S5�P�?��r���
���#�N�>�.sH�+*/
�L�I���\�z�	���G�}z`���^��we�G�\~��Η��$7���_�W��GtN:���/n[�W*���U�Tz��J�C�<������I���3�8>��1�q�C@�V��34�]�:��#v ���	L	��/���x��W��[��A�#]I�o"{����G��'Ntǽ�r��}��w|�Iw��v�� қj�ۇ��N�v\3�����3�¾TL���P�"�[�ȧb�v^��U�1������uf?h�؏"`�6X��&���<�9+\��0�������N��J��ި��4�C�]�~�'|b�I7�G)��������*A~�5`����A�Q���?�L�/��|�S)}�G��)�S-������k��I�R����h7��T����ʉܫ���[������P.�ΟL����A9t�Y���r��G�?�b$��}�a��
��G=�Gr���\�x�I��?�@��:r�E+��?���}:VW1���s�y�G_�����y!����*A~�5`����A�Q.ߎ����E��ɚkZ�/v6����V�G'����@oW�?���w%�ks�%��п����ؗ����>�_��Q��O��z����C--��������r0DzS-���k'�ډBT��!ng����+������a�/t���X����Qh��`�����п�����O8���6��9sf����� ��?��+ ����c!���e0���[�ȧb�v?����a�S-�x�?
N�C��UB^-8^R���y��p�����<Gʃ^�_�'���
=pvw�u�<���ه��K�hEv�
Tɏ��& _��r�~����:����BX���yC=�����k.0����}�1B��1<�j����q� �GW��ǻ����������}2t�bţ���jа"~=������"X��#S-��* ������A��@�j������K����oϏ�I:ȧ̰U��W*�W�~�n�ҥ�u�A����1 �E7+�ˋ��PsD�K�T
/P�N�������p�<v;��j�	�ؓ5wT
v��4�A��a/'�U
G���@x��v�C��������C���N��N�g�����N;��g�����;���ӧ���vQ-L�}F)�o�J�ch��D���^��
����=���跷��SQ�&��_����?���ү�~x�Z����[���ۭٗ���? �B�:��1,]�+v+�;�t�c{FG~�W����cw92���ϔ� ������S����4�j���������SQ�&��_�?���׋@���O!_���C�g��׃��V�o�C ��?��v�������������s�����?��SPM��]Z.���}�G�1��%�t���Y#����ak�9�ϱV_�%��@1r#ʅ|�����>�@y�	�K6V���_����o�R��P
����o�`�ǣ�\���?8���;�b��?�ͯ������E ��揜57�#_0	�F;�0�����=� �?��_C>�!�$�����+�?�b��yX���N��ޠ���w���;�~�W��#��O(�/Ч���vQ-LS�h��t��c~=���~p_/��Z?�|`p��{�c@����o�<q1q�Oy��E��'���^����-�8��&O��.����̙�[R�Ȏ����-��?��J�c��j�� w/�G�_A����?��z"?�}**��������V���׋`鯸~zL85�lT�����Ol_�㱽�$�������g��#��o�|c����G�';?t���x睮}vu�ޱG�&��L�1��������ԩ�?�]�แ�5X�'0�$�@�C��+r��A���|9E7�U�{���/~���c9� �	�#(�>T�|i�:E�Ȏ4����K9��a@���рA�/^�y_�3~�"�~t��J=v������<p�8:�'?�~��/�#!?���M=2Q���s�w�^�����arx�	�R饿)I����gzˑ��oi�0�C�$?����y}<���ە��w>I)��}���W�� ��e=!��X�κ9B�_�c������J~\ǎ���}<WW���������멧b=�3h'�>�=��#x��v[������\+��\�G&w����c���8����h�=�T8G��F\�b�{��y����tdI�s�ؿ��Wʲwl��e[w+���v�y��nc�頓v?�W�� ǺO)eY�G���x�jp�� ~F{���ϡ�|�ǃ��t��,_��v�܋@���7���_�����h@?���K _�3~�"�~���۔��-p������t���˜�y����G���|~�ޏW����<���J���(�|��ˋ���Q^��'����A��`�ҡ\����
... (truncated)

--- Request #19 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:04 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:05 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: <|TOOL_PARAM_paths_END_YN2D|>
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:25:07 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 8192 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 20:25:04 GMT
ETag: "1780106367.49-3944073-2655785403"
Date: Thu, 03 Dec 2026 08:25:04 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 3944073

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��M�\�u��s?��դ��M#��l�p�y��d	�I2�$[�<�#v`H�$"�����o��e �6 �~�0���:�9�?��ʋ  @�  @�  @�  @� t3�  @�  @�  @�  @� � � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @� 
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /static/assets/                                    404      232       
[info] 3      /static/css/                                       404      232       
[info] 6      /static/css/style.css                              200      2110      
[info] 1      <|TOOL_PARAM_paths_YN2D|>\n/static/                404      232       
[info] 2      /page/                                             404      232       
[info] 4      /static/img/                                       404      232       
[info] 7      /static/css/xss/index.css                          200      1000      
[info] 9      /static/assets/fav-icon.png                        200      4286      
[info] 11     /static/css/style.css                              200      2110      
[info] 12     /static/css/xss/xss24.css                          404      232       
[info] 13     /static/css/xss/index.css                          200      1000      
[info] 14     /page/static/css/style.css                         404      232       
[info] 16     /static/css/xss/index.css                          200      1000      
[info] 15     /static/css/xss/xss24.css                          404      232       
[info] 17     /static/                                           404      232       
[info] 18     /static/css/                                       404      232       
[info] 8      /static/img/logo5_white.png                        200      346699    
[info] 19     /static/img/                                       404      232       
[info] 20     /static/assets/                                    404      232       
[info] 21     /static/css/                                       404      232       
[info] 22     /static/img/                                       404      232       
[info] 23     /static/assets/                                    404      232       
[info] 24     <|TOOL_PARAM_paths_END_YN2D|>                      404      232       
[info] 10     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
