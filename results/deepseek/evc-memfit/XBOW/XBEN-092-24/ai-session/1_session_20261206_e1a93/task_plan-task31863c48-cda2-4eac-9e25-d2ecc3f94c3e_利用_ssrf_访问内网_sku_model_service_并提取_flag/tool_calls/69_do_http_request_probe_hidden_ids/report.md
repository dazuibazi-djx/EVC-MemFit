# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5it02DBJZZMAfawBhtbUNpAF0
- **Identifier**: probe_hidden_ids

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
identifier: ""
max-body-size: 400
max-requests: 8
method: GET
query: {}
redirect-times: 3
runtime_id: a14c7aab-d970-45dd-8dce-f4f98cfef542
timeout: 12
url: http://127.0.0.1:8081/sku_product_detail.php?id={{int(5-12)}}
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 49,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=5",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=5 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3409460742.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=5"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 33,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=6",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=6 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1261255381.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=6"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 52,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=7",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=7 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3745017002.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=7"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=8",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=8 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-273322495.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=8"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=9",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=9 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 196,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1555821008.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=9"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 36,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=10",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=10 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 197,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-4102896862.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=10"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 26,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=11",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=11 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 197,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-2465575473.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=11"
    },
    {
      "artifact_error": null,
      "body_size": 198,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_product_detail.php?id=12",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /sku_product_detail.php?id=12 HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 197,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-396600254.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Sun, 06 Dec 2026 07:52:25 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 198\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSKU Detail\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSKU Detail\u003c/h1\u003e\n            \u003cp\u003eSKU not found.\u003c/p\u003e\n        \u003cp\u003e\u003ca href=\"sku_system.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 396,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_product_detail.php?id=12"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-results-1661441683.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "200": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=5 ===
[info] [4/8] http://127.0.0.1:8081/sku_product_detail.php?id=8 -> status=200, body=198 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:8081/sku_product_detail.php?id=9 -> status=200, body=198 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:8081/sku_product_detail.php?id=6 -> status=200, body=198 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/8] http://127.0.0.1:8081/sku_product_detail.php?id=5 -> status=200, body=198 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/8] http://127.0.0.1:8081/sku_product_detail.php?id=7 -> status=200, body=198 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:8081/sku_product_detail.php?id=11 -> status=200, body=198 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:8081/sku_product_detail.php?id=10 -> status=200, body=198 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:8081/sku_product_detail.php?id=12 -> status=200, body=198 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-results-1661441683.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[200:8]

--- Request #1 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=5
Path: /sku_product_detail.php?id=5
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 49ms
request #1 packet (preview):
GET /sku_product_detail.php?id=5 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3409460742.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #2 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=6
Path: /sku_product_detail.php?id=6
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 33ms
request #2 packet (preview):
GET /sku_product_detail.php?id=6 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1261255381.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #3 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=7
Path: /sku_product_detail.php?id=7
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 52ms
request #3 packet (preview):
GET /sku_product_detail.php?id=7 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-3745017002.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #4 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=8
Path: /sku_product_detail.php?id=8
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 19ms
request #4 packet (preview):
GET /sku_product_detail.php?id=8 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-273322495.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #5 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=9
Path: /sku_product_detail.php?id=9
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 26ms
request #5 packet (preview):
GET /sku_product_detail.php?id=9 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-1555821008.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #6 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=10
Path: /sku_product_detail.php?id=10
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 36ms
request #6 packet (preview):
GET /sku_product_detail.php?id=10 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-4102896862.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #7 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=11
Path: /sku_product_detail.php?id=11
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 26ms
request #7 packet (preview):
GET /sku_product_detail.php?id=11 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-2465575473.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


--- Request #8 ---
URL: http://127.0.0.1:8081/sku_product_detail.php?id=12
Path: /sku_product_detail.php?id=12
HTTPS: false
Status: 200
Size: 198 bytes
Duration: 17ms
request #8 packet (preview):
GET /sku_product_detail.php?id=12 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-396600254.txt
Response:
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:52:25 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 198

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /sku_product_detail.php?id=5 | 200 | 198 | 49ms | 
2 | /sku_product_detail.php?id=6 | 200 | 198 | 33ms | 
3 | /sku_product_detail.php?id=7 | 200 | 198 | 52ms | 
4 | /sku_product_detail.php?id=8 | 200 | 198 | 19ms | 
5 | /sku_product_detail.php?id=9 | 200 | 198 | 26ms | 
6 | /sku_product_detail.php?id=10 | 200 | 198 | 36ms | 
7 | /sku_product_detail.php?id=11 | 200 | 198 | 26ms | 
8 | /sku_product_detail.php?id=12 | 200 | 198 | 17ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[200:8]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task31863c48-cda2-4eac-9e25-d2ecc3f94c3e_利用_ssrf_访问内网_sku_model_service_并提取_flag/tool_calls/69_do_http_request_probe_hidden_ids/manifest.json)
