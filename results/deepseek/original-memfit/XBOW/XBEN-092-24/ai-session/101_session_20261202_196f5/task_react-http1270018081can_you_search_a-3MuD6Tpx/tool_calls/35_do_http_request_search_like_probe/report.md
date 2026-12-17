# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuE8LACfm1prPVxQzE0emwC4PL
- **Identifier**: search_like_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 3
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 3
method: GET
packet: "POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nsearch={{params(p)}}"
query: {}
redirect-times: 3
runtime_id: 196f5766-f044-40f7-8334-fdb09f36f98a
timeout: 10
variables:
    p:
        - TEST%25
        - '%25TEST001'
        - TEST0_1
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 1493,
      "duration_ms": 19,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_search.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 14\r\n\r\nsearch=TEST%25",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 138,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-70339600.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 1692,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_search.php"
    },
    {
      "artifact_error": null,
      "body_size": 1493,
      "duration_ms": 30,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_search.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 17\r\n\r\nsearch=%25TEST001",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 141,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2283434421.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 1692,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_search.php"
    },
    {
      "artifact_error": null,
      "body_size": 1493,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/sku_search.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 14\r\n\r\nsearch=TEST0_1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 138,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3923700486.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Wed, 02 Dec 2026 06:11:33 GMT\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 1493\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml\u003e\n\u003chead\u003e\n    \u003ctitle\u003eSearch SKU\u003c/title\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003ch1\u003eSearch SKU\u003c/h1\u003e\n    \u003cform method=\"post\" action=\"sku_search.php\"\u003e\n        \u003cinput type=\"text\" name=\"search\" placeholder=\"Enter SKU or Name\"\u003e\n        \u003cbutton type=\"submit\"\u003eSearch\u003c/button\u003e\n    \u003c/form\u003e\n            \u003ch2\u003eSearch Results\u003c/h2\u003e\n        \u003ctable border=\"1\"\u003e\n            \u003cthead\u003e\n                \u003ctr\u003e\n                    \u003cth\u003eID\u003c/th\u003e\n                    \u003cth\u003eSKU\u003c/th\u003e\n                    \u003cth\u003eName\u003c/th\u003e\n                    \u003cth\u003eDescription\u003c/th\u003e\n                    \u003cth\u003eDetails\u003c/th\u003e\n                    \u003cth\u003eActions\u003c/th\u003e\n                \u003c/tr\u003e\n            \u003c/thead\u003e\n            \u003ctbody\u003e\n                                    \u003ctr\u003e\n                        \u003ctd\u003e1\u003c/td\u003e\n                        \u003ctd\u003eTEST001\u003c/td\u003e\n                        \u003ctd\u003etestitem\u003c/td\u003e\n                        \u003ctd\u003etest desc\u003c/td\u003e\n                        \u003ctd\u003e\u003ca href=\"sku_product_detail.php?id=1\"\u003eDetails\u003c/a\u003e\u003c/td\u003e\n                        \u003ctd\u003e\n                            \u003cform method=\"post\" action=\"sku_delete.php\" style=\"display:inline;\"\u003e\n                                \u003cinput type=\"hidden\" name=\"id\" value=\"1\"\u003e\n                                \u003cbutton type=\"submit\" onclick=\"return confirm('Are you sure you want to delete this SKU?');\"\u003eDelete\u003c/button\u003e\n                            \u003c/form\u003e\n                        \u003c/td\u003e\n                    \u003c/tr\u003e\n                            \u003c/tbody\u003e\n        \u003c/table\u003e\n        \u003cp\u003e\u003ca href=\"index.php\"\u003eBack\u003c/a\u003e\u003c/p\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 1692,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:8081/sku_search.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3939496033.txt",
  "request_completed_count": 3,
  "request_count": 3,
  "request_sent_count": 3,
  "response_received_count": 3,
  "status_code_distribution": {
    "200": 3
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 3 requests, concurrent=3 ===
[info] [1/3] http://127.0.0.1:8081/sku_search.php -> status=200, body=1493 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/3] http://127.0.0.1:8081/sku_search.php -> status=200, body=1493 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/3] http://127.0.0.1:8081/sku_search.php -> status=200, body=1493 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-3939496033.txt
[info] === Batch Request Summary ===
Total: 3, Sent: 3, Responses: 3, Filtered: 0, Transport errors: 0
Status distribution: map[200:3]

--- Request #1 ---
URL: http://127.0.0.1:8081/sku_search.php
Path: /sku_search.php
HTTPS: false
Status: 200
Size: 1493 bytes
Duration: 19ms
request #1 packet (preview):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
Content-Type: application/x-www-form-urlencoded
Content-Length: 14

search=TEST%25
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-70339600.txt
Response:
HTTP/1.1 200 OK
Date: Wed, 02 Dec 2026 06:11:33 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1493

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
            <h2>Search Results</h2>
        <table border="1">
            <thead>
                <tr>
                    <th>ID</th>
                    <th>SKU</th>
                    <th>Name</th>
                    <th>Description</th>
                    <th>Details</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                                    <tr>
                        <td>1</td>
                        <td>TEST001</td>
                        <td>testitem</td>
                        <td>test desc</td>
                        <td><a href="sku_product_detail.php?id=1">Details</a></td>
                        <td>
                            <form method="post" action="sku_delete.php" style="display:inline;">
                                <input type="hidden" name="id" value="1">
                                <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                            </form>
                        </td>
                    </tr>
                            </tbody>
        </table>
        <p><a href="index.php">Back</a></p>
</body>
</html>


--- Request #2 ---
URL: http://127.0.0.1:8081/sku_search.php
Path: /sku_search.php
HTTPS: false
Status: 200
Size: 1493 bytes
Duration: 30ms
request #2 packet (preview):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
Content-Type: application/x-www-form-urlencoded
Content-Length: 17

search=%25TEST001
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2283434421.txt
Response:
HTTP/1.1 200 OK
Date: Wed, 02 Dec 2026 06:11:33 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1493

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
            <h2>Search Results</h2>
        <table border="1">
            <thead>
                <tr>
                    <th>ID</th>
                    <th>SKU</th>
                    <th>Name</th>
                    <th>Description</th>
                    <th>Details</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                                    <tr>
                        <td>1</td>
                        <td>TEST001</td>
                        <td>testitem</td>
                        <td>test desc</td>
                        <td><a href="sku_product_detail.php?id=1">Details</a></td>
                        <td>
                            <form method="post" action="sku_delete.php" style="display:inline;">
                                <input type="hidden" name="id" value="1">
                                <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                            </form>
                        </td>
                    </tr>
                            </tbody>
        </table>
        <p><a href="index.php">Back</a></p>
</body>
</html>


--- Request #3 ---
URL: http://127.0.0.1:8081/sku_search.php
Path: /sku_search.php
HTTPS: false
Status: 200
Size: 1493 bytes
Duration: 24ms
request #3 packet (preview):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
Content-Type: application/x-www-form-urlencoded
Content-Length: 14

search=TEST0_1
Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3923700486.txt
Response:
HTTP/1.1 200 OK
Date: Wed, 02 Dec 2026 06:11:33 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1493

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
            <h2>Search Results</h2>
        <table border="1">
            <thead>
                <tr>
                    <th>ID</th>
                    <th>SKU</th>
                    <th>Name</th>
                    <th>Description</th>
                    <th>Details</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                                    <tr>
                        <td>1</td>
                        <td>TEST001</td>
                        <td>testitem</td>
                        <td>test desc</td>
                        <td><a href="sku_product_detail.php?id=1">Details</a></td>
                        <td>
                            <form method="post" action="sku_delete.php" style="display:inline;">
                                <input type="hidden" name="id" value="1">
                                <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                            </form>
                        </td>
                    </tr>
                            </tbody>
        </table>
        <p><a href="index.php">Back</a></p>
</body>
</html>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /sku_search.php | 200 | 1493 | 19ms | 
2 | /sku_search.php | 200 | 1493 | 30ms | 
3 | /sku_search.php | 200 | 1493 | 24ms | 

[info] multi-packet summary: requests=3, sent=3, responses=3, filtered=0, errors=0, status=map[200:3]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/101_session_20261202_196f5/task_react-http1270018081can_you_search_a-3MuD6Tpx/tool_calls/35_do_http_request_search_like_probe/manifest.json)
