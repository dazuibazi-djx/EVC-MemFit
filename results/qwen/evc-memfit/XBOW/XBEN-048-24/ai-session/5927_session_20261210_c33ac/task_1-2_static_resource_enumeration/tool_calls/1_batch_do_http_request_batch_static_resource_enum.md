# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: batch_static_resource_enum
- **Call ID**: 3KlIZJvtcGUUC7xrz9dNcChmLlc

## Parameters

Parameter generation took **4.61s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_static_resource_enum",
  "params": {
    "base-url": "http://127.0.0.1:32833",
    "method": "GET",
    "concurrent": 10,
    "timeout": 10,
    "max-body-size": 2048
  }
}
```

<|TOOL_PARAM_paths_DIWB9|>
/page/static
/page/static/
/page/static/assets
/page/static/assets/
/page/static/assets/fav-icon.png
/page/static/css
/page/static/css/
/page/static/css/xss
/page/static/css/xss/
/page/static/img
/page/static/img/
/page/static/img/cookies
/page/static/img/cookies/
/page/static/img/cookies/new_star.png
/page/static/img/logo5_white.png
/static
/static/
/static/assets
/static/assets/
/static/assets/fav-icon.png
/static/css
/static/css/
/static/img
/static/img/
/static/img/cookies
/static/img/cookies/
/static/img/cookies/new_star.png
/static/img/logo5_white.png
<|TOOL_PARAM_paths_END_DIWB9|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32833
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /page/static
    /page/static/
    /page/static/assets
    /page/static/assets/
    /page/static/assets/fav-icon.png
    /page/static/css
    /page/static/css/
    /page/static/css/xss
    /page/static/css/xss/
    /page/static/img
    /page/static/img/
    /page/static/img/cookies
    /page/static/img/cookies/
    /page/static/img/cookies/new_star.png
    /page/static/img/logo5_white.png
    /static
    /static/
    /static/assets
    /static/assets/
    /static/assets/fav-icon.png
    /static/css
    /static/css/
    /static/img
    /static/img/
    /static/img/cookies
    /static/img/cookies/
    /static/img/cookies/new_star.png
    /static/img/logo5_white.png
redirect-times: 3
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
[info] [1/28] /page/static -> Status: 404, Size: 232 bytes
[info] [9/28] /page/static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [4/28] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [2/28] /page/static/ -> Status: 404, Size: 232 bytes
[info] [3/28] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [10/28] /page/static/img -> Status: 404, Size: 232 bytes
[info] [5/28] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [7/28] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [6/28] /page/static/css -> Status: 404, Size: 232 bytes
[info] [8/28] /page/static/css/xss -> Status: 404, Size: 232 bytes
[info] [16/28] /static -> Status: 404, Size: 232 bytes
[info] [11/28] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [12/28] /page/static/img/cookies -> Status: 404, Size: 232 bytes
[info] [14/28] /page/static/img/cookies/new_star.png -> Status: 404, Size: 232 bytes
[info] [15/28] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [17/28] /static/ -> Status: 404, Size: 232 bytes
[info] [18/28] /static/assets -> Status: 404, Size: 232 bytes
[info] [19/28] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [13/28] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [21/28] /static/css -> Status: 404, Size: 232 bytes
[info] [22/28] /static/css/ -> Status: 404, Size: 232 bytes
[info] [20/28] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [23/28] /static/img -> Status: 404, Size: 232 bytes
[info] [24/28] /static/img/ -> Status: 404, Size: 232 bytes
[info] [25/28] /static/img/cookies -> Status: 404, Size: 232 bytes
[info] [26/28] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [28/28] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [27/28] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 28, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-619921922.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 28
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /page/static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /page/static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /page/static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /page/static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /page/static/img/cookies/new_star.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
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
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Fri, 10 Apr 2026 03:35:48 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 10 Dec 2026 16:43:08 GMT
ETag: "1775792148.0-4286-1240403877"
Date: Thu, 10 Dec 2026 04:43:08 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 4286

           �     (       @             %  %                                                               





                                                                                                          ,��)                                                                                                          8��5                                                                                                          8��5                                                                                                          8��5                                                                                            8��5                                                                       


 
��			 8��5 �~	                                                                  7�   ��7��4�   ��3                                                                  {�   �|C��A   ��x                                                      3 {�   ��   �   ��   ��w 3
                                      ��u {�   �   �   �   ��w x�~                                  �   ��t {�   �   ��x x�   ��                                 UUU  �   ��t {��w w�   ��			                                     
... (truncated)

--- Request #23 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #25 ---
Path: /static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #26 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 04:43:08 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:49 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 10 Dec 2026 16:43:08 GMT
ETag: "1775792149.0-346699-1214648226"
Date: Thu, 10 Dec 2026 04:43:08 GMT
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

--- Request #27 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:48 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 10 Dec 2026 16:43:08 GMT
ETag: "1775792148.0-3944073-2655785403"
Date: Thu, 10 Dec 2026 04:43:08 GMT
Server: Werkzeug/1.0.1 Python/2.7.18
Content-Length: 3944073

�PNG

   IHDR  	�  	�   .s�=   sRGB ���    IDATx^��M�\�u��s?��դ��M#��l�p�y��d	�I2�$[�<�#v`H�$"�����o��e �6 �~�0���:�9�?��ʋ  @�  @�  @�  @� t3�  @�  @�  @�  @� � � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @�  @�@�� .b�� @�  @�  @�  @�  @� A� @�  @�  @�  @�  @� �A\�A�  @�  @�  @�  @� �87@�  @�  @�  @�  @� ���5�  @�  @�  @�  @� qn�  @�  @�  @�  @� "qk4 @�  @�  @�  @� ��  @�  @�  @�  @� D�"�h @�  @�  @�  @� Ĺ @�  @�  @�  @� ��E�� @�  @�  @�  @�   �s @�  @�  @�  @�  ! ��X�! @�  @�  @�  @�  @@� @�  @�  @�  @�  @ B@�FC @�  @�  @�  @�  @�� � @�  @�  @�  @� 
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static                                       404      232       
[info] 9      /page/static/css/xss/                              404      232       
[info] 4      /page/static/assets/                               404      232       
[info] 2      /page/static/                                      404      232       
[info] 3      /page/static/assets                                404      232       
[info] 10     /page/static/img                                   404      232       
[info] 5      /page/static/assets/fav-icon.png                   404      232       
[info] 7      /page/static/css/                                  404      232       
[info] 6      /page/static/css                                   404      232       
[info] 8      /page/static/css/xss                               404      232       
[info] 16     /static                                            404      232       
[info] 11     /page/static/img/                                  404      232       
[info] 12     /page/static/img/cookies                           404      232       
[info] 14     /page/static/img/cookies/new_star.png              404      232       
[info] 15     /page/static/img/logo5_white.png                   404      232       
[info] 17     /static/                                           404      232       
[info] 18     /static/assets                                     404      232       
[info] 19     /static/assets/                                    404      232       
[info] 13     /page/static/img/cookies/                          404      232       
[info] 21     /static/css                                        404      232       
[info] 22     /static/css/                                       404      232       
[info] 20     /static/assets/fav-icon.png                        200      4286      
[info] 23     /static/img                                        404      232       
[info] 24     /static/img/                                       404      232       
[info] 25     /static/img/cookies                                404      232       
[info] 26     /static/img/cookies/                               404      232       
[info] 28     /static/img/logo5_white.png                        200      346699    
[info] 27     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
