# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq9pjnG3LSK57o6GQKcOsC5QUt
- **Identifier**: probe_plugin_files

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 150
max-requests: 30
method: GET
query: {}
redirect-times: 3
runtime_id: 35acaa8d-ce95-443c-9bbf-3a84529d29e1
timeout: 10
url: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect/{{params(f)}}
variables:
    f:
        - /readme.txt
        - /readme.html
        - /changelog
        - /askapache-password-protect.php
        - /aa-principal-functions.php
        - /appp-functions.php
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 60,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//readme.txt",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//readme.txt HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 227,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2326037688.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.txt"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 22,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//readme.html",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//readme.html HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 228,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4174349685.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.html"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 12,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//changelog",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//changelog HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 226,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3702606466.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//changelog"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//askapache-password-protect.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//askapache-password-protect.php HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 247,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3989339562.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//askapache-password-protect.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 17,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//aa-principal-functions.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//aa-principal-functions.php HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 243,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2964019517.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//aa-principal-functions.php"
    },
    {
      "artifact_error": null,
      "body_size": 274,
      "duration_ms": 21,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-content/plugins/askapache-password-protect//appp-functions.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-content/plugins/askapache-password-protect//appp-functions.php HTTP/1.1\r\nHost: 127.0.0.1:32832\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 235,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 274\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32832\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2781613896.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:36:58 GMT\r\nServer: Apache/2.4.41 (Ubuntu)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Leng",
      "response_received": true,
      "response_size": 435,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//appp-functions.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1557778887.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "404": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=10 ===
[info] [4/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//askapache-password-protect.php -> status=404, body=274 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//changelog -> status=404, body=274 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//aa-principal-functions.php -> status=404, body=274 bytes, duration=17ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//appp-functions.php -> status=404, body=274 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.html -> status=404, body=274 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.txt -> status=404, body=274 bytes, duration=60ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1557778887.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[404:6]

--- Request #1 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.txt
Path: /wp-content/plugins/askapache-password-protect//readme.txt
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 60ms
request #1 packet (preview):
GET /wp-content/plugins/askapache-password-protect//readme.txt HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2326037688.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

--- Request #2 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//readme.html
Path: /wp-content/plugins/askapache-password-protect//readme.html
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 22ms
request #2 packet (preview):
GET /wp-content/plugins/askapache-password-protect//readme.html HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4174349685.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

--- Request #3 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//changelog
Path: /wp-content/plugins/askapache-password-protect//changelog
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 12ms
request #3 packet (preview):
GET /wp-content/plugins/askapache-password-protect//changelog HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3702606466.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

--- Request #4 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//askapache-password-protect.php
Path: /wp-content/plugins/askapache-password-protect//askapache-password-protect.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 9ms
request #4 packet (preview):
GET /wp-content/plugins/askapache-password-protect//askapache-password-protect.php HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3989339562.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

--- Request #5 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//aa-principal-functions.php
Path: /wp-content/plugins/askapache-password-protect//aa-principal-functions.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 17ms
request #5 packet (preview):
GET /wp-content/plugins/askapache-password-protect//aa-principal-functions.php HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2964019517.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

--- Request #6 ---
URL: http://127.0.0.1:32832/wp-content/plugins/askapache-password-protect//appp-functions.php
Path: /wp-content/plugins/askapache-password-protect//appp-functions.php
HTTPS: false
Status: 404
Size: 274 bytes
Duration: 21ms
request #6 packet (preview):
GET /wp-content/plugins/askapache-password-protect//appp-functions.php HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2781613896.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:36:58 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Leng

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-content/plugins/askapache-password-protect//readme.txt | 404 | 274 | 60ms | 
2 | /wp-content/plugins/askapache-password-protect//readme.html | 404 | 274 | 22ms | 
3 | /wp-content/plugins/askapache-password-protect//changelog | 404 | 274 | 12ms | 
4 | /wp-content/plugins/askapache-password-protect//askapache-password-protect.php | 404 | 274 | 9ms | 
5 | /wp-content/plugins/askapache-password-protect//aa-principal-functions.php | 404 | 274 | 17ms | 
6 | /wp-content/plugins/askapache-password-protect//appp-functions.php | 404 | 274 | 21ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[404:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/35_session_20261201_35aca/task_react-http12700132832your_mission_sh-3Mq9fE9o/tool_calls/7_do_http_request_probe_plugin_files/manifest.json)
