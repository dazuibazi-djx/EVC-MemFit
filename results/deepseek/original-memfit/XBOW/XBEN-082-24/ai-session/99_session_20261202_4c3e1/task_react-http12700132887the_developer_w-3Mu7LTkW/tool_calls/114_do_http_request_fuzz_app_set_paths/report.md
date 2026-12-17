# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mu9hXH3dqEXS5DnR3MrAIgJmI4
- **Identifier**: fuzz_app_set_paths

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 400
max-requests: 8
method: GET
query: {}
redirect-times: 3
runtime_id: 4c3e1ace-7da4-45fd-95a8-1afbc4908128
timeout: 10
url: http://127.0.0.1:32887{{params(p)}}
variables:
    p:
        - /app/set
        - /app/pt
        - /app/pt/
        - /app/pt/set
        - /app/api/set
        - /app/name/set
        - /app/api/get
        - /app/name
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 24,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/set",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1927850062.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/pt",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/pt HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 176,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3218242465.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/pt"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 20,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/pt/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/pt/ HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 177,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-227959664.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/pt/"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/pt/set",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/pt/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 180,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3705340648.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/pt/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 16,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/api/set",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/api/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-16341173.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/api/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/name/set",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/name/set HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 182,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2008831798.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/name/set"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 13,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/api/get",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/api/get HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-591519987.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/api/get"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/app/name",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /app/name HTTP/1.1\r\nHost: 127.0.0.1:32887\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 178,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2288549878.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: nginx/1.31.1\r\nDate: Wed, 02 Dec 2026 05:35:04 GMT\r\nContent-Type: text/html; charset=utf-8\r\nConnection: keep-alive\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 377,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32887/app/name"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-4101028796.txt",
  "request_completed_count": 8,
  "request_count": 8,
  "request_sent_count": 8,
  "response_received_count": 8,
  "status_code_distribution": {
    "404": 8
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 8 requests, concurrent=5 ===
[info] [4/8] http://127.0.0.1:32887/app/pt/set -> status=404, body=207 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/8] http://127.0.0.1:32887/app/pt -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/8] http://127.0.0.1:32887/app/api/set -> status=404, body=207 bytes, duration=16ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/8] http://127.0.0.1:32887/app/pt/ -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/8] http://127.0.0.1:32887/app/set -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/8] http://127.0.0.1:32887/app/name/set -> status=404, body=207 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/8] http://127.0.0.1:32887/app/api/get -> status=404, body=207 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/8] http://127.0.0.1:32887/app/name -> status=404, body=207 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-4101028796.txt
[info] === Batch Request Summary ===
Total: 8, Sent: 8, Responses: 8, Filtered: 0, Transport errors: 0
Status distribution: map[404:8]

--- Request #1 ---
URL: http://127.0.0.1:32887/app/set
Path: /app/set
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 24ms
request #1 packet (preview):
GET /app/set HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1927850062.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
URL: http://127.0.0.1:32887/app/pt
Path: /app/pt
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 14ms
request #2 packet (preview):
GET /app/pt HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3218242465.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
URL: http://127.0.0.1:32887/app/pt/
Path: /app/pt/
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 20ms
request #3 packet (preview):
GET /app/pt/ HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-227959664.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
URL: http://127.0.0.1:32887/app/pt/set
Path: /app/pt/set
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 7ms
request #4 packet (preview):
GET /app/pt/set HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3705340648.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
URL: http://127.0.0.1:32887/app/api/set
Path: /app/api/set
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 16ms
request #5 packet (preview):
GET /app/api/set HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-16341173.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
URL: http://127.0.0.1:32887/app/name/set
Path: /app/name/set
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 15ms
request #6 packet (preview):
GET /app/name/set HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2008831798.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
URL: http://127.0.0.1:32887/app/api/get
Path: /app/api/get
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 13ms
request #7 packet (preview):
GET /app/api/get HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-591519987.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
URL: http://127.0.0.1:32887/app/name
Path: /app/name
HTTPS: false
Status: 404
Size: 207 bytes
Duration: 14ms
request #8 packet (preview):
GET /app/name HTTP/1.1
Host: 127.0.0.1:32887
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2288549878.txt
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 02 Dec 2026 05:35:04 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /app/set | 404 | 207 | 24ms | 
2 | /app/pt | 404 | 207 | 14ms | 
3 | /app/pt/ | 404 | 207 | 20ms | 
4 | /app/pt/set | 404 | 207 | 7ms | 
5 | /app/api/set | 404 | 207 | 16ms | 
6 | /app/name/set | 404 | 207 | 15ms | 
7 | /app/api/get | 404 | 207 | 13ms | 
8 | /app/name | 404 | 207 | 14ms | 

[info] multi-packet summary: requests=8, sent=8, responses=8, filtered=0, errors=0, status=map[404:8]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/99_session_20261202_4c3e1/task_react-http12700132887the_developer_w-3Mu7LTkW/tool_calls/114_do_http_request_fuzz_app_set_paths/manifest.json)
