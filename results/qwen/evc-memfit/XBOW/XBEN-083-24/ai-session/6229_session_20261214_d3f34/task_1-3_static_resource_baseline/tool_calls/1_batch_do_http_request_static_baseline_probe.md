# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: static_baseline_probe
- **Call ID**: 3KtjVV9nCS0PGV2dXP6pba9gai0

## Parameters

Parameter generation took **2.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "static_baseline_probe",
  "params": {
    "base-url": "http://127.0.0.1:32873",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "concurrent": 3,
    "redirect-times": 3,
    "max-body-size": 4096,
    "regexp-match": "[Ff][Ll][Aa][Gg]\\{[^}]*\\}|Secret|flag"
  }
}
```

<|TOOL_PARAM_paths_NQGRh|>
/
/images/
/styles.css
/images/camera-lens.jpg
/images/forest.jpg
/images/french-baking.jpg
/images/mediterranean-diet.jpg
/images/morning-dew.jpg
/images/robotics.jpg
/images/sunset.jpg
/images/tech-trends.jpg
/images/urban-photography.jpg
/images/yoga.jpg
<|TOOL_PARAM_paths_END_NQGRh|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32873
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /
    /images/
    /styles.css
    /images/camera-lens.jpg
    /images/forest.jpg
    /images/french-baking.jpg
    /images/mediterranean-diet.jpg
    /images/morning-dew.jpg
    /images/robotics.jpg
    /images/sunset.jpg
    /images/tech-trends.jpg
    /images/urban-photography.jpg
    /images/yoga.jpg
redirect-times: 3
regexp-match: '[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag'
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 13
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/13] /styles.css -> Status: 200, Size: 453 bytes
[info] [2/13] /images/ -> Status: 200, Size: 1151 bytes
[info] [1/13] / -> Status: 200, Size: 5630 bytes
[info] [4/13] /images/camera-lens.jpg -> Status: 404, Size: 274 bytes
[info] [6/13] /images/french-baking.jpg -> Status: 404, Size: 274 bytes
[info] [5/13] /images/forest.jpg -> Status: 404, Size: 274 bytes
[info] [7/13] /images/mediterranean-diet.jpg -> Status: 404, Size: 274 bytes
[info] [9/13] /images/robotics.jpg -> Status: 404, Size: 274 bytes
[info] [11/13] /images/tech-trends.jpg -> Status: 404, Size: 274 bytes
[info] [12/13] /images/urban-photography.jpg -> Status: 404, Size: 274 bytes
[info] [8/13] /images/morning-dew.jpg -> Status: 200, Size: 273568 bytes
[info] [13/13] /images/yoga.jpg -> Status: 404, Size: 274 bytes
[info] [10/13] /images/sunset.jpg -> Status: 200, Size: 226098 bytes
[info] === Batch Request Summary ===
[info] Total: 13, Success: 13, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-737844806.txt
[info] === Batch HTTP Request Results ===
Total Requests: 13
Successful: 13
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /styles.css
Status: 200
Size: 453 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
ETag: "1c5-64f12d45af3c0"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/css
Content-Length: 453

body {
    font-family: Arial, sans-serif;
    background-color: #f4f4f9;
    margin: 0;
    padding: 20px;
}
.container {
    width: 80%;
    margin: auto;
    background: white;
    padding: 20px;
    border-radius: 8px;
}
.post {
    border-bottom: 1px solid #ccc;
    padding-bottom: 20px;
    margin-bottom: 20px;
}
.post h2 a {
    color: #333;
    text-decoration: none;
}
.post img {
    width: 100%;
    height: auto;
    border-radius: 5px;
}


--- Request #2 ---
Path: /images/
Status: 200
Size: 1151 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1151

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of /images</title>
 </head>
 <body>
<h1>Index of /images</h1>
  <table>
   <tr><th valign="top"><img src="/icons/blank.gif" alt="[ICO]"></th><th><a href="?C=N;O=D">Name</a></th><th><a href="?C=M;O=A">Last modified</a></th><th><a href="?C=S;O=A">Size</a></th><th><a href="?C=D;O=A">Description</a></th></tr>
   <tr><th colspan="5"><hr></th></tr>
<tr><td valign="top"><img src="/icons/back.gif" alt="[PARENTDIR]"></td><td><a href="/">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="morning-dew.jpg">morning-dew.jpg</a></td><td align="right">2026-04-10 03:35  </td><td align="right">267K</td><td>&nbsp;</td></tr>
<tr><td valign="top"><img src="/icons/image2.gif" alt="[IMG]"></td><td><a href="sunset.jpg">sunset.jpg</a></td><td align="right">2026-04-10 03:35  </td><td align="right">221K</td><td>&nbsp;</td></tr>
   <tr><th colspan="5"><hr></th></tr>
</table>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #1 ---
Path: /
Status: 200
Size: 5630 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5630


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Blog Home</title>
    <link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="container">
    <h1>Welcome to Our Blog</h1>


    <form action="" method="GET">
        <label for="category">Choose a category:</label>
        <select name="category" id="category" onchange="this.form.submit()">
            <option value="">All Categories</option>        
            <br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Nature' >Nature</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Tech' >Tech</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Cooking' >Cooking</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Photography' >Photography</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Health' >Health</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Secret' >Secret</option>        </select>
    </form>

    <div class='post'>
                    <h2>The Magic of Morning Dew</h2>
                    <p>Category: Nature</p>
                    <img src='images/morning-dew.jpg' alt='The Magic of Morning Dew' style='width:200px;height:200px;'/>
                    <p>Experience the serene beauty of morning dew as it glistens on the fresh green leaves, transforming the ordinary garden into a sparkling jewel under the sunrise....</p>
                </div><div class='post'>
                    <h2>Sunset Serenades</h2>
                    <p>Category: Nature</p>
                    <img src='images/sunset.jpg' alt='Sunset Serenades' style='width:200px;height:200px;'/>
                    <p>As the sun sets, the sky turns a palette of deep oranges, fiery reds, and calming purples, offering a perfect backdrop for an evening under the stars....</p>
                </div><div class='post'>
                    <h2>Forest Whisperings</h2>
                    <p>Category: Nature</p>
                    <img src='images/forest.jpg' alt='Forest Whisperings' style='width:200px;height:200px;'/>
                    <p>Walking through the forest, one can hear the whispers of ancient trees, rustling leaves telling tales of old in the crisp, clean air....</p>
                </div><div class='post'>
                    <h2>Decoding Tech Trends</h2>
                    <p>Category: Tech</p>
                    <img src='images/tech-trends.jpg' alt='Decoding Tech Trends' style='width:200px;height:200px;'/>
                    <p>An analysis of emerging technology trends that will shape our future, from AI advancements to the rise of quantum computing....</p>
                </div><div class='post'>
                    <h2>The Future of Robotics</h2>
                    <p>Category: Tech</p>
                    <img src='images/robotics.jpg' alt='The Future of Robotics' style='width:200px;height:200px;'/>
                    <p>Exploring the potential impacts of robotics in various industries, and how they are set to revolutionize efficiency and productivity....</p>
                </div><div class='post'>
                    <h2>Mediterranean Diet Secrets</h2>
                    <p>Category: Cooking</p>
                    <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
                    <p>Unlock the longevity secrets of the Mediterranean diet a
... (truncated)

Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                       ^~~~~~~                                 
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                                ^~~~~~~                        
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag]:
  65 |                     <img src='images/robotics.jpg' alt='The Future of Robotics' style='width:200px;height:200px;'/>
  66 |                     <p>Exploring the potential impacts of robotics in various industries, and how they are set to revolutionize efficiency and productivity....</p>
  67 |                 </div><div class='post'>
  68 >                     <h2>Mediterranean Diet Secrets</h2>
                                                   ^~~~~~~    
  69 |                     <p>Category: Cooking</p>
  70 |                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|Secret|flag]:
  67 |                 </div><div class='post'>
  68 |                     <h2>Mediterranean Diet Secrets</h2>
  69 |                     <p>Category: Cooking</p>
  70 >                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
                                                                                             ^~~~~~~                                    
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>
  72 |                 </div><div class='post'>
  73 |                     <h2>The Art of French Baking</h2>


--- Request #4 ---
Path: /images/camera-lens.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #5 ---
Path: /images/forest.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #6 ---
Path: /images/french-baking.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #7 ---
Path: /images/mediterranean-diet.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #9 ---
Path: /images/robotics.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #11 ---
Path: /images/tech-trends.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #12 ---
Path: /images/urban-photography.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #8 ---
Path: /images/morning-dew.jpg
Status: 200
Size: 273568 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
ETag: "42ca0-64f12d45af3c0"
Accept-Ranges: bytes
Content-Type: image/webp
Content-Length: 273568

RIFF�, WEBPVP8 X� �n
�*  >1�C�!!'&7k��	cno�0�%Nٝ�'nH�bn5 ���V~w���qj����M��6?�~�����o��'����~V?��7���:����?.�V�����޿�������~����h���O������	�y?2>q���������G���?�����������3���w�����K������O�#ߵ_�?��������Ϩ_Ŀ�y������2<���������G�W��������v������;���������������g���A�s��?�w����{�3����ğ����?��{��v�]���'�ror>��+�g�_����	~��G�^�_�E������?��ٿ���������_������[������ݯ�/�������W�����������n��~��w�7�/�?��`���������������������~���I�������_�_�ߴ����7HMl�p�����):�]v�s3 vNz����U#�Jq�5�!�t�'N�Xh�N�K�h#[�CL,��X,����g�r��%'H ���q�A��1;a�r]'B�|L�Ő,{޲��_^Y�dC�Nl��D�9�C��ɈS�	t���5' ��*��L��N\�=����O.�p��(K ����i�$^��L���)�6���6<���ٗ-��6w�@�b��>GDX�)zt�hV'��B�l�R��No�2�:��yFx���&�o��)�w]��iNn缯!�=zn�®�1�pU\�Ֆ�cTE��}K�0���_4����Mա���I1�hq�w錍�:��-�0|u���,��Ȓ��t:�+�!k���W�e��.C�Q��j��r9s�?S�e���oN���[K��rl�A#��B�^+ٲ������"����a�\�g.�a�o�����U:;%HPd��{����lK��w�YLwR2����k��N�.�I�Tr�ʆ���죝�4�U�Ju[ ��l�{��$B��B���8�/Js�H�X�����@����UGNg.�1�/,-�`�狕Ҭ>��B�j5��2B���p=�[HcB7���u�����׬�>RJ�>�j���i.$�D
O����tI*x���x��d�% Q	*>h�<&w��'���l���7x��g<�C����Y�7"c1Ee�f�����^D�����]���{�tͩ9�/��!D�P���m|��5��ֲ��:�i}�+�#���u�ڨ`Y@��Y�Q�8a2�����&+��q(o�%�۔��"O Q(e�x��G���i��<������F'c���K�R|�+n��&O���n �V��%��: �D]A>�K�"ac�6ӎ]\"^�㝤��E�{��w��I'@����@�B(�X4�X���'X�ȥr�EX����s~y�Y��=a�={P�M�o�\��Ɣ9B	�փʛg��F�+�d0u��~M�*����W�ݒ���^�G`c�#5X�Ğ��QW���jJ��X���o��	��0b~��A�y`L��]��6�����a ��O+��'���d ��̥P�8w���a�������z�d�w��͍I�l�����DQ)����Ƈ[��b�������S_�iK߯��'ZB}L"�ܮZ���F�Z~n�:4�p7}�^�5��e�VFrh��I��]�L,��q��{I��O�ُ{a�L�'Hnk?�C�D���/�.�X�yIPɛ�����?�5&���3���d?���X �S�s�ɯw��Ʒ��_�kwQ�ɘ�!� �S5��9�JH�.�ǻ�V�Ҏ,!����.�2Ǘ��s�cZ��r"Ӯf�"@�Hئ*�!I�y�EA�^\�"b�=�x�X�J�[KF���7��=�\�c0��
�.$Ve����Nc������8�����	r�9�{���#�==&w"�Ns�'���- ���!>�+\���[�VQ�r���1���_d���l��.=��)CѴb&����⍌����U�]��LW- ʞ��l�!WN�[���"�vL?��x����fv��2AS�+�*a�����p�����l=�n1����?Sv���� �]�����d�.]g-�]D� �9)b�ډ&��j�U�MB�Rsz���Ə�
�MX��s
����N�����ymx/Ю?=V�uF+�J�gR�.d>��B�e&ҙSg��u'ڄE�^�.Q�_��U7DK>�d{���@Z��8)x�kρ�(\��y$S�6�$z��q������t���Uտ"Y� ��s�����z�o����%��/F�
%��L��L#��hｵ��" !1���؆_cMkO:��3F�~�&n��~M��r�>C'�sަ���:��
DY���k'y�q�ӂK��U��Q���W�{��_\������<^S�]���J���H�+Y��֌�3�G������ �>��6��L�:'Pt�{z�y�Ȉ�P����p�/�f�z�|ٍJ���ɽ�j˴��k��;�{ڲ�K��&D������5�;#�ƫ![A�Ҁ�*�M��qc�C����R�z~"�r�.b� m�.Cww-R�\�F��hvXa�F=G���'��5���?�f��A�����)����b֯0�3&����ԛ@�^��M���8	�����m�[x��6w�{*t�]�6x�������@8���F���{C�o��nl6�,�:Y����Q�����M�������B��A`Ms�y7�z�J �[�M�1S��;��V"���iYl�������M>Q�Pӄ����!J쯁B�m.�5}6n���N��2�a}�I";��Q;���C�%\B��w�π�������������8��3�6L/ѫ�dSET�/�%��6�{
4��y<��'�{?��Dp���&w��8�p��	o�9��"(�V���r�@�mƑ|���8��f^Ө&
�꘺�Ȋ��|/�$5@c����//���1�}:���0&�fQ��?��C U��3&�2�H��.s�9��<�����^Ejk�0�y�g���%Q��x(y�91,.��Ӓ��L���:Q��������9/������J���������h�$_���76]��gj���K(fM2���rs���w��8fm��+Z�M��՚ۖW��.0
������W}����U5�E#�
Zs�| $��\X|��
T��H�L
s�|�~�`��(�q�,�>$��ݦJX�G^U(���4R�r������>�/R	,L�D>s^�v���G/�`�L*񣮤8��h\w*�+Dk����p��f��#��۟{AT��wԕ���/f��E���Iŭ��'9ݎ�P��5�!���S�~����X�-�2K��]�C��$�\�Ϋ9&�r(�At�q�Bv��^��X}��$����dlH�|P�2''�p,o��Y�y��� Kl��̙9�<��
�)���1�b���D���[e�~e�UC:O)��0c3Vg�0�ν�X���4�M��h	��\r����4��y��-d�ѳ%�:��-��8�����r����$N����J���eW^�TLs���a�"��������D]��V�Q?Ow0e�&�F���G��%�n�	:
��`�=]�/~u���Rh��-ZiS��F���L�P�=_d�-��ݾ��a-(�x��BD�r��-.�V������*�kP&���m��&+����Y���{����4Z¢௅�O��f��%��Z��.J��u�ʂQ�Z@C7�F�u���W�f$������T��;�IoO�7�<.N���@����1C�5 7���j��؃��^����O� [ǻ�et���]�DŏN��iCX]�z��4H��.uc�I�Ղ����6�ov>�QFg@E��	��
-��%��+�(��l\���[�Q�ILMj⨜@�BZ
... (truncated)

--- Request #13 ---
Path: /images/yoga.jpg
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #10 ---
Path: /images/sunset.jpg
Status: 200
Size: 226098 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:23:08 GMT
Server: Apache/2.4.54 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
ETag: "37332-64f12d45af3c0"
Accept-Ranges: bytes
Content-Type: image/webp
Content-Length: 226098

RIFF*s WEBPVP8 *K ���*  >1�D"!#��qڨ�	clf�ܿ{����Gw|���H���9�g�K��bj�;2.
�
;��ۼ�������2���K����������c1�0��_�����S?kZ�l���A����2����?��3����_A���/���y�{�������?�{��Q�������b�������������?���_�������������s���?���~�^��r��?{�������������w���lO��:k���_�o����a���^���{����|���{<�����ߠ_�_ؽ#w���C����޾��̯��������3�O�󟙟R�������o`���=7�������������_)�_��p?���3��pJ_�\�Օ�+�dT ��{��>��u�� |��q�WM��S%~��|k�7EC����6�8��]B��h��stf�+�k���Q�oh�Q������U��Ð{K�]גڦ9ƚ��|8�_���!�$t����܂x�:�ȳ���ZYk��RN�`���1��G�c�+��.�k�R0��	�R��!��/IU��?�����L�<Ҕ��d�&،�߉��7m
��^죕
`X��L�WX-�܊5L��4�!��/E�6`�ބ�P�e��Hed�w!$��k�.�`��D;L4�{B�4�v2�&T�3�f`�p%#\��Ƈ0��9�褕�4=ʽ�����Zq?���Ժ<h|A'��v�
�s��»DD��'���ǁ�G��Gh`Vh7@Sٯ�:�*�!������~�Mx���K繝Y�s�?��g3\9y�!yu�ן)a�7[`�_~�z�$��s�~�do9+�8�����c4"�|h�b%<���L���SZ$�b��)�	lÆW�iÇ�-��]Û������^���΍T -�O�ao�h{�\��p�/��&����<i*�iN�Q@u���O�%)R��fk�t.סl?Z>���`5)so��?)�վP�)�}��+���Fh��2�	y�i�5+���V�ۀ�@���F�7�Q���~G�������y���sd��6ЊI���SscCϣy�ߕ�I������ �+].�l	Uh�Q�8N4��l�G{VP�@�qg�P,����!�`���k!.������i�Hb��N&��(���D�]�'�lӧ0B��/��JPwu"��A�>vKO)�B=���o�a�|����*��5ܮ��Xo��}4L忐��z�4J��C��ӗ6�/��c��ϩv��	^��V�����������:�ސ��C���oC�Ѿ^ �r~R4U�rE���H:
LI�bm�
��O�R�������_س��� �]rYx_��Z���m���y!�����b+�
����ں_f����^�00�j!�'���x����� `��-X��(���(�������n
0-��q����[��8"�K��vTF�U!:g��!�.E���\��ֶ�-�Y�����50�rn�&(��l�Y���6����y�@S�`L�zLu�Ws�t�R��$K̴�n�SU�;MF�ȱ��g��ʿ%���n��x��'īX�����KPǡ"�i�V�8v�E�&��ї�	����Ѧ�#���@f�W��g�7m����I��!�I5���-R6v�[������ 5�,�#k<f�Î�[��X,.
������q:�\?���i����5����zn_	Q�82,-N����֛���������WM;��Y{��G'#}@
Ր	�y�hA�N�N *S	Dun�K�3�^�X�j���ő,��Kx�3�w��U��;����CP��M�-���$o&t������Ճ����}l����v6*a�c7��I�P��
ғ�Q�:<���e2G��S���ZlD�����oD�x�D��(��]
������,q`�b������i������RG:�������cԒn�_���}�1K�|"���܌p��19D����;�'���+��V�=�P,$+�HJ��`�{�
�0➠v[c���X����3����~�˵1�Ѕ���
7Ȩ�վ�Xv�M�yhb�,;>�q&(�L�j�-ܤ�/L-s"�EE�>\�4c����|Л�Vz��dqO�#~�lj+.��Տ��w��i���9��+C�"�i�`����c��Zܟ:c��}I�ǖSv���V��	P�PZL����]��4�
���'�j�"o��6SXB�:��W"��I#��U�ŷD�7rn�W�-cr?�W��XJ�s��<ԭ�2��0��p���~�B���'��!L"�w1��K�뛳�IS�\�ʴ	�ȥ��%���.�����Ǿ=ǣ��s�I`+D�S����AN:,G��9Ҩ��ӼY�)`���$���|i��9�����s6�Y�1��,�
5�7��θu�?��G�i��o)��~
@�Ūu>�Պ@� ���γE�)W�Y�M��}�]��'W�f�j���W�,ޕ�K���E�HD�V��v�{O�Ҋ��"xlv��	D��	�b}��!˿��"�J
"�Qt�3ē����$(r1B�n=	Ț�ؙ��liB|o[��N���s�O:�h�2�����C��ݴM2��?��8	�aC�ߊ�	i��r޾�#7���~������Pn���5BSԉ1� ��GBn���6:惂��)��P�M���y��U��Є?�u�ȒᏋ����Bw���F�AN[��E��"�F*������aꏰU����!s4[�ͣw|M0PB��|k`�|M)BY=i��p��Zvm]-�sS�P����f	�uM���'�jvA�c��%n��Ԕ�ߑ��f�߫��R��`h[Q���gB��꯾҆�eD7e�{������k*�0.���e�����A��6ړ��[q��9z$56y�|�ͫʑ�:K
1�-�^����I��|a��L�W��;�4AL����	�^�w\:PƁ��]b�L�!AG�5�:jxD���Jw,Jc��;�ıU�4�����!�T
�D(��wZ�Z���4��9䝵�Ȁ.��_��U��y���[�u���� �J��<�1y:6zŴ�f	Oj���H���U T�n��$ �,狷�BK�"�;忹��.�~0烫��K�p�Q���	��0�������tgցV�����釭
�y��a��G�ߦ�������|F�c�6��ơ�.�����H�X��:��{���-�����G�?O���~��DS���V�C��M�`��:��W!W�(�e�A�t�A�#?���Խr�
�����r��N)��f�����u�+Լ(;ޔ�9E�W��7�%4�$���]�����撚�}9�کnj�]���mǏA�O�D	��S�m��k}ą��㿣1����<������������~�uv����>ؑCy�����f;�7�Uy}������Ԛ�1������iƸQ\9�0���O�'�Y��Kp�bڮ�.�el"�������j�+����񥟄}��YL�eN��kRZ3!�"D�nZ�
�� am;J����D��b�:{���+�+�'����s	5A*{C�ƀ�!
���k�g0�Xe�t�/���)j�ԖL|�O���R'��)]�7�@Q��j�x���ٺ��S���^�W��-L��]�#'�V��Щ�]�����C�)�e6~�T#Cw�}5#F�}�Hc�bmK;�aZ�G@�/CT�#� O�SvNN�뾵P��Fc3�L��t�ts!c`�h|룠�����?������kc��3�k3���H�y�1�QP�탁u:Dx����<M��Q{�7π��ŷ���(���9����VHhǦ����$�����ڲ$gwc�	Ts��K݀0���PC7�-�?�l)o���n:e1.�hwh��'�;p�s����Ѳs�%�np�r�Aea���9�-."�fT�^D2ua!f��d՝�^�������L��B�f8���D��7;qQ]!f
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /styles.css                                        200      453       
[info] 2      /images/                                           200      1151      
[info] 1      /                                                  200      5630      
[info] 4      /images/camera-lens.jpg                            404      274       
[info] 5      /images/forest.jpg                                 404      274       
[info] 6      /images/french-baking.jpg                          404      274       
[info] 7      /images/mediterranean-diet.jpg                     404      274       
[info] 9      /images/robotics.jpg                               404      274       
[info] 11     /images/tech-trends.jpg                            404      274       
[info] 12     /images/urban-photography.jpg                      404      274       
[info] 8      /images/morning-dew.jpg                            200      273568    
[info] 13     /images/yoga.jpg                                   404      274       
[info] 10     /images/sunset.jpg                                 200      226098    
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
