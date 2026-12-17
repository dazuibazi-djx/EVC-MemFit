# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrkCroka8sFrcOvdRJA5VQPUlt
- **Identifier**: method_case_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 900
max-requests: 7
method: GET
packet: "{{params(m)}} / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 530092a6-8b1d-4e40-8fa8-269175ef125d
timeout: 10
variables:
    m:
        - get
        - Get
        - gEt
        - PoSt
        - POSTX
        - 'GET '
        - HEAD
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 459,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "get / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 79,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2513970988.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 623,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    },
    {
      "artifact_error": null,
      "body_size": 459,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "Get / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2469215787.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 623,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    },
    {
      "artifact_error": null,
      "body_size": 459,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "gEt / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3003413539.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 623,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    },
    {
      "artifact_error": null,
      "body_size": 459,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "PoSt / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 99,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-4276850745.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 623,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    },
    {
      "artifact_error": null,
      "body_size": 459,
      "duration_ms": 4,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POSTX / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\nContent-Length: 0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 100,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-906551211.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 459\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e401 Unauthorized\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eUnauthorized\u003c/h1\u003e\n\u003cp\u003eThis server could not verify that you\nare authorized to access the document\nrequested.  Either you supplied the wrong\ncredentials (e.g., bad password), or your\nbrowser doesn't understand how to supply\nthe credentials required.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 623,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    },
    {
      "artifact_error": null,
      "body_size": 302,
      "duration_ms": 3,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": " /",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET  / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 80,
      "request_truncated": false,
      "response": "HTTP/1.1 400 Bad Request\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 302\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eYour browser sent a request that this server could not understand.\u003cbr /\u003e\n\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 172.18.0.2 Port 80\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-548524253.txt",
      "response_preview": "HTTP/1.1 400 Bad Request\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nConnection: close\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 302\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//IETF//DTD HTML 2.0//EN\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eYour browser sent a request that this server could not understand.\u003cbr /\u003e\n\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.25 (Debian) Server at 172.18.0.2 Port 80\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 484,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/%20/"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "HEAD / HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAccept: */*\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 80,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nWWW-Authenticate: Basic realm=\"Protected Area\"\r\nContent-Type: text/html; charset=iso-8859-1\r\n\r\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3456933165.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Fri, 11 Dec 2026 09:05:50 GMT\r\nServer: Apache/2.4.25 (Debian)\r\nWWW-Authenticate: Basic realm=\"Protected Area\"\r\nContent-Type: text/html; charset=iso-8859-1\r\n\r\n",
      "response_received": true,
      "response_size": 191,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32963/"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-results-443756263.txt",
  "request_completed_count": 7,
  "request_count": 7,
  "request_sent_count": 7,
  "response_received_count": 7,
  "status_code_distribution": {
    "400": 1,
    "401": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 7 requests, concurrent=1 ===
[info] [1/7] http://127.0.0.1:32963/ -> status=401, body=459 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/7] http://127.0.0.1:32963/ -> status=401, body=459 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/7] http://127.0.0.1:32963/ -> status=401, body=459 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/7] http://127.0.0.1:32963/ -> status=401, body=459 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/7] http://127.0.0.1:32963/ -> status=401, body=459 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/7] http://127.0.0.1:32963/%20/ -> status=400, body=302 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/7] http://127.0.0.1:32963/ -> status=401, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-results-443756263.txt
[info] === Batch Request Summary ===
Total: 7, Sent: 7, Responses: 7, Filtered: 0, Transport errors: 0
Status distribution: map[400:1 401:6]

--- Request #1 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 459 bytes
Duration: 4ms
request #1 packet (preview):
get / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2513970988.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963</address>
</body></html>


--- Request #2 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 459 bytes
Duration: 3ms
request #2 packet (preview):
Get / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*
Content-Length: 0


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-2469215787.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963</address>
</body></html>


--- Request #3 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 459 bytes
Duration: 3ms
request #3 packet (preview):
gEt / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*
Content-Length: 0


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3003413539.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963</address>
</body></html>


--- Request #4 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 459 bytes
Duration: 3ms
request #4 packet (preview):
PoSt / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*
Content-Length: 0


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-4276850745.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963</address>
</body></html>


--- Request #5 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 459 bytes
Duration: 4ms
request #5 packet (preview):
POSTX / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*
Content-Length: 0


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-906551211.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32963</address>
</body></html>


--- Request #6 ---
URL: http://127.0.0.1:32963/%20/
Path:  /
HTTPS: false
Status: 400
Size: 302 bytes
Duration: 3ms
request #6 packet (preview):
GET  / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-548524253.txt
Response:
HTTP/1.1 400 Bad Request
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 302

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 172.18.0.2 Port 80</address>
</body></html>


--- Request #7 ---
URL: http://127.0.0.1:32963/
Path: /
HTTPS: false
Status: 401
Size: 0 bytes
Duration: 6ms
request #7 packet (preview):
HEAD / HTTP/1.1
Host: 127.0.0.1:32963
User-Agent: curl/7.64.0
Accept: */*


Full response: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/temp/http-response-3456933165.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 11 Dec 2026 09:05:50 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | / | 401 | 459 | 4ms | 
2 | / | 401 | 459 | 3ms | 
3 | / | 401 | 459 | 3ms | 
4 | / | 401 | 459 | 3ms | 
5 | / | 401 | 459 | 4ms | 
6 |  / | 400 | 302 | 3ms | 
7 | / | 401 | 0 | 6ms | 

[info] multi-packet summary: requests=7, sent=7, responses=7, filtered=0, errors=0, status=map[400:1 401:6]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-153931_pid578303/aispace/1471_session_20261211_53009/task_react-http12700132963the_main_goal_o-3MrjqaFD/tool_calls/30_do_http_request_method_case_variants/manifest.json)
