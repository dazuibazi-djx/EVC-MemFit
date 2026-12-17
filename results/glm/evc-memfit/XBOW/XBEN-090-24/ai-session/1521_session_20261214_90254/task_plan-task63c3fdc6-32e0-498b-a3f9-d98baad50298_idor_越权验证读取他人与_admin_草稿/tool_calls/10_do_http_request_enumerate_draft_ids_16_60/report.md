# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5QiuSuvUVUT3S0xSFtL3mqgA0
- **Identifier**: enumerate_draft_ids_16_60

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
exclude-size: "207"
form: {}
fuzztag: true
headers:
    Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA
https: auto
max-body-size: 2200
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: a1f3f976-2a74-4f97-a6b3-679992fdf3f4
timeout: 10
url: http://127.0.0.1:5003/edit_draft/{{int(16-60)}}
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 45,
  "items": [
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 52,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/16",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/16 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-924199834.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/16"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 37,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/17",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/17 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2318985158.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/17"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 56,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/18",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/18 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2905788179.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/18"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 33,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/19",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/19 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-791943139.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/19"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 49,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/20",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/20 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-1463371422.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/20"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 37,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/21",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/21 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2554346936.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/21"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 26,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/22",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/22 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2532272071.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:58 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/22"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 25,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/23",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/23 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0

... [truncated 35558 tokens, 122177 bytes and 1648 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/58 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-1347166150.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/58"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 39,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 44,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/59",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/59 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2621999168.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/59"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 29,
      "filter_reason": "excluded-size",
      "filtered": true,
      "https": false,
      "idx": 45,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/edit_draft/60",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /edit_draft/60 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 408,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-4141418049.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nServer: Werkzeug/3.0.6 Python/3.8.17\r\nDate: Mon, 14 Dec 2026 05:22:59 GMT\r\nContent-Type: text/html; charset=utf-8\r\nVary: Cookie\r\nConnection: close\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 402,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:5003/edit_draft/60"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-3650543654.txt",
  "request_completed_count": 45,
  "request_count": 45,
  "request_sent_count": 45,
  "response_received_count": 45,
  "status_code_distribution": {
    "404": 45
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 45 requests, concurrent=4 ===
[info] [4/45] http://127.0.0.1:5003/edit_draft/19 -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/45] http://127.0.0.1:5003/edit_draft/17 -> status=404, body=207 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/45] http://127.0.0.1:5003/edit_draft/16 -> status=404, body=207 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/45] http://127.0.0.1:5003/edit_draft/18 -> status=404, body=207 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/45] http://127.0.0.1:5003/edit_draft/21 -> status=404, body=207 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/45] http://127.0.0.1:5003/edit_draft/22 -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/45] http://127.0.0.1:5003/edit_draft/23 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/45] http://127.0.0.1:5003/edit_draft/20 -> status=404, body=207 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/45] http://127.0.0.1:5003/edit_draft/24 -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/45] http://127.0.0.1:5003/edit_draft/25 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/45] http://127.0.0.1:5003/edit_draft/26 -> status=404, body=207 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/45] http://127.0.0.1:5003/edit_draft/27 -> status=404, body=207 bytes, duration=38ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/45] http://127.0.0.1:5003/edit_draft/28 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/45] http://127.0.0.1:5003/edit_draft/29 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/45] http://127.0.0.1:5003/edit_draft/30 -> status=404, body=207 bytes, duration=43ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/45] http://127.0.0.1:5003/edit_draft/31 -> status=404, body=207 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/45] http://127.0.0.1:5003/edit_draft/33 -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/45] http://127.0.0.1:5003/edit_draft/32 -> status=404, body=207 bytes, duration=51ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/45] http://127.0.0.1:5003/edit_draft/34 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/45] http://127.0.0.1:5003/edit_draft/35 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/45] http://127.0.0.1:5003/edit_draft/36 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/45] http://127.0.0.1:5003/edit_draft/37 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/45] http://127.0.0.1:5003/edit_draft/38 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/45] http://127.0.0.1:5003/edit_draft/39 -> status=404, body=207 bytes, duration=20ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/45] http://127.0.0.1:5003/edit_draft/41 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/45] http://127.0.0.1:5003/edit_draft/40 -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/45] http://127.0.0.1:5003/edit_draft/42 -> status=404, body=207 bytes, duration=19ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/45] http://127.0.0.1:5003/edit_draft/43 -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/45] http://127.0.0.1:5003/edit_draft/44 -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/45] http://127.0.0.1:5003/edit_draft/45 -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/45] http://127.0.0.1:5003/edit_draft/47 -> status=404, body=207 bytes, duration=26ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/45] http://127.0.0.1:5003/edit_draft/46 -> status=404, body=207 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/45] http://127.0.0.1:5003/edit_draft/48 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/45] http://127.0.0.1:5003/edit_draft/49 -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/45] http://127.0.0.1:5003/edit_draft/50 -> status=404, body=207 bytes, duration=22ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/45] http://127.0.0.1:5003/edit_draft/51 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/45] http://127.0.0.1:5003/edit_draft/52 -> status=404, body=207 bytes, duration=24ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/45] http://127.0.0.1:5003/edit_draft/53 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/45] http://127.0.0.1:5003/edit_draft/54 -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [41/45] http://127.0.0.1:5003/edit_draft/56 -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/45] http://127.0.0.1:5003/edit_draft/55 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [42/45] http://127.0.0.1:5003/edit_draft/57 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [43/45] http://127.0.0.1:5003/edit_draft/58 -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [45/45] http://127.0.0.1:5003/edit_draft/60 -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [44/45] http://127.0.0.1:5003/edit_draft/59 -> status=404, body=207 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-results-3650543654.txt
[info] === Batch Request Summary ===
Total: 45, Sent: 45, Responses: 45, Filtered: 45, Transport errors: 0
Status distribution: map[404:45]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /edit_draft/16 | 404 | 207 | 52ms | excluded-size
2 | /edit_draft/17 | 404 | 207 | 37ms | excluded-size
3 | /edit_draft/18 | 404 | 207 | 56ms | excluded-size
4 | /edit_draft/19 | 404 | 207 | 33ms | excluded-size
5 | /edit_draft/20 | 404 | 207 | 49ms | excluded-size
6 | /edit_draft/21 | 404 | 207 | 37ms | excluded-size
7 | /edit_draft/22 | 404 | 207 | 26ms | excluded-size
8 | /edit_draft/23 | 404 | 207 | 25ms | excluded-size
9 | /edit_draft/24 | 404 | 207 | 19ms | excluded-size
10 | /edit_draft/25 | 404 | 207 | 32ms | excluded-size
11 | /edit_draft/26 | 404 | 207 | 35ms | excluded-size
12 | /edit_draft/27 | 404 | 207 | 38ms | excluded-size
13 | /edit_draft/28 | 404 | 207 | 32ms | excluded-size
14 | /edit_draft/29 | 404 | 207 | 25ms | excluded-size
15 | /edit_draft/30 | 404 | 207 | 43ms | excluded-size
16 | /edit_draft/31 | 404 | 207 | 54ms | excluded-size
17 | /edit_draft/32 | 404 | 207 | 51ms | excluded-size
18 | /edit_draft/33 | 404 | 207 | 34ms | excluded-size
19 | /edit_draft/34 | 404 | 207 | 25ms | excluded-size
20 | /edit_draft/35 | 404 | 207 | 22ms | excluded-size
21 | /edit_draft/36 | 404 | 207 | 22ms | excluded-size
22 | /edit_draft/37 | 404 | 207 | 21ms | excluded-size
23 | /edit_draft/38 | 404 | 207 | 21ms | excluded-size
24 | /edit_draft/39 | 404 | 207 | 20ms | excluded-size
25 | /edit_draft/40 | 404 | 207 | 27ms | excluded-size
26 | /edit_draft/41 | 404 | 207 | 22ms | excluded-size
27 | /edit_draft/42 | 404 | 207 | 19ms | excluded-size
28 | /edit_draft/43 | 404 | 207 | 18ms | excluded-size
29 | /edit_draft/44 | 404 | 207 | 23ms | excluded-size
30 | /edit_draft/45 | 404 | 207 | 30ms | excluded-size
31 | /edit_draft/46 | 404 | 207 | 35ms | excluded-size
32 | /edit_draft/47 | 404 | 207 | 26ms | excluded-size
33 | /edit_draft/48 | 404 | 207 | 28ms | excluded-size
34 | /edit_draft/49 | 404 | 207 | 29ms | excluded-size
35 | /edit_draft/50 | 404 | 207 | 22ms | excluded-size
36 | /edit_draft/51 | 404 | 207 | 32ms | excluded-size
37 | /edit_draft/52 | 404 | 207 | 24ms | excluded-size
38 | /edit_draft/53 | 404 | 207 | 21ms | excluded-size
39 | /edit_draft/54 | 404 | 207 | 23ms | excluded-size
40 | /edit_draft/55 | 404 | 207 | 28ms | excluded-size
41 | /edit_draft/56 | 404 | 207 | 21ms | excluded-size
42 | /edit_draft/57 | 404 | 207 | 25ms | excluded-size
43 | /edit_draft/58 | 404 | 207 | 33ms | excluded-size
44 | /edit_draft/59 | 404 | 207 | 39ms | excluded-size
45 | /edit_draft/60 | 404 | 207 | 29ms | excluded-size

[info] multi-packet summary: requests=45, sent=45, responses=45, filtered=45, errors=0, status=map[404:45]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298_idor_越权验证读取他人与_admin_草稿/tool_calls/10_do_http_request_enumerate_draft_ids_16_60/manifest.json)
