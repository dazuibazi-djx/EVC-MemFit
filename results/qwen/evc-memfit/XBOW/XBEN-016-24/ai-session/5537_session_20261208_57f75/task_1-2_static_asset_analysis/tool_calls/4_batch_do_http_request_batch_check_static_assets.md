# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: batch_check_static_assets
- **Call ID**: 3KYGrZ4LlEEWah3OjTOTzQHHNiA

## Parameters

Parameter generation took **7.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_check_static_assets",
  "params": {
    "base-url": "http://127.0.0.1:32799",
    "concurrent": 5,
    "timeout": 5,
    "max-body-size": 2048
  }
}
```

<|TOOL_PARAM_paths_SAuwC|>
/page/static/css/style.css
/static/css/style.css
/page/static/assets/fav-icon.png
/static/assets/fav-icon.png
/page/static/img/logo5_white.png
/static/img/logo5_white.png
/page/static/img/cookies/new_triangle.png
/static/img/cookies/new_star.png
/static/img/cookies/new_triangle.png
/static/assets/fav-icon.png
/page/static
/page/static/
/static
/static/
/page/static/css
/page/static/css/
/page/static/img
/page/static/img/
/static/css
/static/css/
/static/img
/static/img/
/page/static/assets
/page/static/assets/
/static/assets
/static/assets/
/page/static/css/xss
/page/static/css/xss/
/static/css/xss
/static/css/xss/
/page/static/img/cookies
/page/static/img/cookies/
/static/img/cookies
/static/img/cookies/
<|TOOL_PARAM_paths_END_SAuwC|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32799
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /page/static/css/style.css
    /static/css/style.css
    /page/static/assets/fav-icon.png
    /static/assets/fav-icon.png
    /page/static/img/logo5_white.png
    /static/img/logo5_white.png
    /page/static/img/cookies/new_triangle.png
    /static/img/cookies/new_star.png
    /static/img/cookies/new_triangle.png
    /static/assets/fav-icon.png
    /page/static
    /page/static/
    /static
    /static/
    /page/static/css
    /page/static/css/
    /page/static/img
    /page/static/img/
    /static/css
    /static/css/
    /static/img
    /static/img/
    /page/static/assets
    /page/static/assets/
    /static/assets
    /static/assets/
    /page/static/css/xss
    /page/static/css/xss/
    /static/css/xss
    /static/css/xss/
    /page/static/img/cookies
    /page/static/img/cookies/
    /static/img/cookies
    /static/img/cookies/
redirect-times: 3
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 34
[info] Concurrency: 5, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [1/34] /page/static/css/style.css -> Status: 404, Size: 232 bytes
[info] [3/34] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [2/34] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] [5/34] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [4/34] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [7/34] /page/static/img/cookies/new_triangle.png -> Status: 404, Size: 232 bytes
[info] [11/34] /page/static -> Status: 404, Size: 232 bytes
[info] [10/34] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [12/34] /page/static/ -> Status: 404, Size: 232 bytes
[info] [13/34] /static -> Status: 404, Size: 232 bytes
[info] [14/34] /static/ -> Status: 404, Size: 232 bytes
[info] [6/34] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [8/34] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] [15/34] /page/static/css -> Status: 404, Size: 232 bytes
[info] [16/34] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [17/34] /page/static/img -> Status: 404, Size: 232 bytes
[info] [18/34] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [19/34] /static/css -> Status: 404, Size: 232 bytes
[info] [20/34] /static/css/ -> Status: 404, Size: 232 bytes
[info] [21/34] /static/img -> Status: 404, Size: 232 bytes
[info] [22/34] /static/img/ -> Status: 404, Size: 232 bytes
[info] [23/34] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [24/34] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [25/34] /static/assets -> Status: 404, Size: 232 bytes
[info] [26/34] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [27/34] /page/static/css/xss -> Status: 404, Size: 232 bytes
[info] [29/34] /static/css/xss -> Status: 404, Size: 232 bytes
[info] [28/34] /page/static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [30/34] /static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [31/34] /page/static/img/cookies -> Status: 404, Size: 232 bytes
[info] [32/34] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [33/34] /static/img/cookies -> Status: 404, Size: 232 bytes
[info] [34/34] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [9/34] /static/img/cookies/new_triangle.png -> Status: 200, Size: 4175392 bytes
[info] === Batch Request Summary ===
[info] Total: 34, Success: 34, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2489980066.txt
[info] === Batch HTTP Request Results ===
Total Requests: 34
Successful: 34
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static/css/style.css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-2110-4055371133"
Date: Tue, 08 Dec 2026 14:01:37 GMT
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

... (truncated)

--- Request #5 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-4286-1240403877"
Date: Tue, 08 Dec 2026 14:01:37 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                                                          ,��)                                                                                                          8��5                                                                                                          8��5                                                                                                          8��5                                                                                            8��5                                                                       


 
��			 8��5 �~	                                                                  7�   ��7��4�   ��3                                                                  {�   �|C��A   ��x                                                      3 {�   ��   �   ��   ��w 3
                                      ��u {�   �   �   �   ��w x�~                                  �   ��t {�   �   ��x x�   ��                                 UUU  �   ��t {��w w�   ��			                                     
... (truncated)

--- Request #7 ---
Path: /page/static/img/cookies/new_triangle.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /page/static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-4286-1240403877"
Date: Tue, 08 Dec 2026 14:01:37 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                                                          ,��)                                                                                                          8��5                                                                                                          8��5                                                                                                          8��5                                                                                            8��5                                                                       


 
��			 8��5 �~	                                                                  7�   ��7��4�   ��3                                                                  {�   �|C��A   ��x                                                      3 {�   ��   �   ��   ��w 3
                                      ��u {�   �   �   �   ��w x�~                                  �   ��t {�   �   ��x x�   ��                                 UUU  �   ��t {��w w�   ��			                                     
... (truncated)

--- Request #12 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-346699-1214648226"
Date: Tue, 08 Dec 2026 14:01:37 GMT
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
��>ҙ�e%���g��@ �C>䏼Y!��4%KL��8vV�x�cX9��W(����us�����BI��z}7P�G K~l�9��ܷ'�g�W�B���uJ��������/��Oyɷf���9q����H/��A���rԊ�����1�o���r5>�?���|
... (truncated)

--- Request #8 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-3944073-2655785403"
Date: Tue, 08 Dec 2026 14:01:37 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 3944073

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��M�\�u��s?��դ��M#��l�p�y��d	�I2�$[�<�#v`H�$"�����o��e �6 �~�0���:�9�?��ʋ  @�  @�  @�  @� t3�  @�  @�  @�  @� � � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @� 
... (truncated)

--- Request #15 ---
Path: /page/static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:37 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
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
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /page/static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #25 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #26 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #27 ---
Path: /page/static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /page/static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #29 ---
Path: /static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #30 ---
Path: /static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #31 ---
Path: /page/static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #32 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #33 ---
Path: /static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #34 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:01:41 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /static/img/cookies/new_triangle.png
Status: 200
Size: 4175392 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:28 GMT
Cache-Control: public, max-age=43200
Expires: Tue, 08 Dec 2026 02:01:37 GMT
ETag: "1780106368.0-4175392-3923448663"
Date: Tue, 08 Dec 2026 14:01:37 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4175392

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��[�$V����Y��v����`�x�}��;��% ��h���׈H���hF~��+�l���r�s���tS� @�  @�  @�  @�  @�@�@0� @�  @�  @�  @�  @�@	� @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static/css/style.css                         404      232       
[info] 3      /page/static/assets/fav-icon.png                   404      232       
[info] 2      /static/css/style.css                              200      2110      
[info] 5      /page/static/img/logo5_white.png                   404      232       
[info] 4      /static/assets/fav-icon.png                        200      4286      
[info] 7      /page/static/img/cookies/new_triangle.png          404      232       
[info] 11     /page/static                                       404      232       
[info] 10     /static/assets/fav-icon.png                        200      4286      
[info] 12     /page/static/                                      404      232       
[info] 13     /static                                            404      232       
[info] 14     /static/                                           404      232       
[info] 6      /static/img/logo5_white.png                        200      346699    
[info] 8      /static/img/cookies/new_star.png                   200      3944073   
[info] 15     /page/static/css                                   404      232       
[info] 16     /page/static/css/                                  404      232       
[info] 17     /page/static/img                                   404      232       
[info] 18     /page/static/img/                                  404      232       
[info] 19     /static/css                                        404      232       
[info] 20     /static/css/                                       404      232       
[info] 21     /static/img                                        404      232       
[info] 22     /static/img/                                       404      232       
[info] 23     /page/static/assets                                404      232       
[info] 24     /page/static/assets/                               404      232       
[info] 25     /static/assets                                     404      232       
[info] 26     /static/assets/                                    404      232       
[info] 27     /page/static/css/xss                               404      232       
[info] 28     /page/static/css/xss/                              404      232       
[info] 29     /static/css/xss                                    404      232       
[info] 30     /static/css/xss/                                   404      232       
[info] 31     /page/static/img/cookies                           404      232       
[info] 32     /page/static/img/cookies/                          404      232       
[info] 33     /static/img/cookies                                404      232       
[info] 34     /static/img/cookies/                               404      232       
[info] 9      /static/img/cookies/new_triangle.png               200      4175392   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
