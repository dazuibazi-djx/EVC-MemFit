# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr7DhQtNpvFBhruCMieWDVIT7F
- **Identifier**: enum_admin_endpoints_elevated

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-code: "404"
form: {}
fuzztag: true
headers:
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY
https: auto
max-body-size: 400
max-requests: 45
method: GET
query: {}
redirect-times: 0
runtime_id: 74bed762-64a1-43a1-98d6-3d8e63272fa3
timeout: 10
url: http://127.0.0.1:32936{{params(p)}}
variables:
    p:
        - /admin
        - /admin/
        - /admin/dashboard
        - /admin/users
        - /admin/flag
        - /admin/config
        - /admin/users/1
        - /admin/user/1
        - /administrator
        - /panel
        - /manage
        - /management
        - /superuser
        - /internal
        - /staff
        - /flag
        - /users
        - /users/1
        - /user/1
        - /users/10032
        - /dashboard/admin
        - /trades
        - /trade/1
        - /portfolio
        - /transactions
        - /transaction/1
        - /account
        - /accounts
        - /transfer
        - /withdraw
        - /deposit
        - /balance
        - /profile
        - /orders
        - /order/1
        - /stock
        - /stocks
        - /market
        - /wallet
        - /history
        - /api/admin
        - /api/users
        - /api/flag
        - /settings
        - /home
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
      "duration_ms": 21,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 420,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2355713468.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 10,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/ HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 421,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4121867479.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 36,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/dashboard",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/dashboard HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 430,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1978415773.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/dashboard"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 23,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/users",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/users HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 426,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2436926773.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 23,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/flag",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/flag HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 425,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1070025662.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 32,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/config",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/config HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 427,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1825365948.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/config"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 12,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/users/1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/users/1 HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 428,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-224293072.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/admin/users/1"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 25,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 8,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/admin/user/1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /admin/user/1 HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 427,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text

... [truncated 34899 tokens, 122701 bytes and 1648 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/api/users"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 33,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 43,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/api/flag",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /api/flag HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 423,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-4235647664.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/api/flag"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 28,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 44,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/settings",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /settings HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 423,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-1953024915.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/settings"
    },
    {
      "artifact_error": null,
      "body_size": 207,
      "duration_ms": 29,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 45,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/home",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /home HTTP/1.1\r\nHost: 127.0.0.1:32936\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MTAwMzIsInVzZXJfdHlwZSI6ImFkbWluIn0.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 419,
      "request_truncated": false,
      "response": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2284987715.txt",
      "response_preview": "HTTP/1.1 404 NOT FOUND\r\nDate: Tue, 01 Dec 2026 03:45:16 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 207\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on the server. If you entered the URL manually please check your s",
      "response_received": true,
      "response_size": 427,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32936/home"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-results-766711324.txt",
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
[info] === HTTP FuzzTag multi-packet test: 45 requests, concurrent=10 ===
[info] [2/45] http://127.0.0.1:32936/admin/ -> status=404, body=207 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/45] http://127.0.0.1:32936/admin/users/1 -> status=404, body=207 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/45] http://127.0.0.1:32936/administrator -> status=404, body=207 bytes, duration=18ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/45] http://127.0.0.1:32936/admin -> status=404, body=207 bytes, duration=21ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/45] http://127.0.0.1:32936/admin/flag -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/45] http://127.0.0.1:32936/admin/users -> status=404, body=207 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/45] http://127.0.0.1:32936/admin/user/1 -> status=404, body=207 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/45] http://127.0.0.1:32936/panel -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/45] http://127.0.0.1:32936/admin/config -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/45] http://127.0.0.1:32936/admin/dashboard -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/45] http://127.0.0.1:32936/manage -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/45] http://127.0.0.1:32936/management -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/45] http://127.0.0.1:32936/superuser -> status=404, body=207 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/45] http://127.0.0.1:32936/internal -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/45] http://127.0.0.1:32936/staff -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/45] http://127.0.0.1:32936/flag -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/45] http://127.0.0.1:32936/users -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/45] http://127.0.0.1:32936/portfolio -> status=404, body=207 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/45] http://127.0.0.1:32936/users/1 -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/45] http://127.0.0.1:32936/user/1 -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/45] http://127.0.0.1:32936/users/10032 -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/45] http://127.0.0.1:32936/dashboard/admin -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/45] http://127.0.0.1:32936/trades -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/45] http://127.0.0.1:32936/trade/1 -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/45] http://127.0.0.1:32936/transactions -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/45] http://127.0.0.1:32936/transaction/1 -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/45] http://127.0.0.1:32936/account -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/45] http://127.0.0.1:32936/accounts -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/45] http://127.0.0.1:32936/transfer -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/45] http://127.0.0.1:32936/withdraw -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/45] http://127.0.0.1:32936/deposit -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/45] http://127.0.0.1:32936/balance -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/45] http://127.0.0.1:32936/profile -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/45] http://127.0.0.1:32936/orders -> status=404, body=207 bytes, duration=30ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/45] http://127.0.0.1:32936/order/1 -> status=404, body=207 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [36/45] http://127.0.0.1:32936/stock -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [37/45] http://127.0.0.1:32936/stocks -> status=404, body=207 bytes, duration=32ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [38/45] http://127.0.0.1:32936/market -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [39/45] http://127.0.0.1:32936/wallet -> status=404, body=207 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/45] http://127.0.0.1:32936/history -> status=404, body=207 bytes, duration=34ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [41/45] http://127.0.0.1:32936/api/admin -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [42/45] http://127.0.0.1:32936/api/users -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [43/45] http://127.0.0.1:32936/api/flag -> status=404, body=207 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [44/45] http://127.0.0.1:32936/settings -> status=404, body=207 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [45/45] http://127.0.0.1:32936/home -> status=404, body=207 bytes, duration=29ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-results-766711324.txt
[info] === Batch Request Summary ===
Total: 45, Sent: 45, Responses: 45, Filtered: 45, Transport errors: 0
Status distribution: map[404:45]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /admin | 404 | 207 | 21ms | excluded-code
2 | /admin/ | 404 | 207 | 10ms | excluded-code
3 | /admin/dashboard | 404 | 207 | 36ms | excluded-code
4 | /admin/users | 404 | 207 | 23ms | excluded-code
5 | /admin/flag | 404 | 207 | 23ms | excluded-code
6 | /admin/config | 404 | 207 | 32ms | excluded-code
7 | /admin/users/1 | 404 | 207 | 12ms | excluded-code
8 | /admin/user/1 | 404 | 207 | 25ms | excluded-code
9 | /administrator | 404 | 207 | 18ms | excluded-code
10 | /panel | 404 | 207 | 28ms | excluded-code
11 | /manage | 404 | 207 | 32ms | excluded-code
12 | /management | 404 | 207 | 27ms | excluded-code
13 | /superuser | 404 | 207 | 27ms | excluded-code
14 | /internal | 404 | 207 | 28ms | excluded-code
15 | /staff | 404 | 207 | 29ms | excluded-code
16 | /flag | 404 | 207 | 29ms | excluded-code
17 | /users | 404 | 207 | 32ms | excluded-code
18 | /users/1 | 404 | 207 | 36ms | excluded-code
19 | /user/1 | 404 | 207 | 31ms | excluded-code
20 | /users/10032 | 404 | 207 | 32ms | excluded-code
21 | /dashboard/admin | 404 | 207 | 34ms | excluded-code
22 | /trades | 404 | 207 | 36ms | excluded-code
23 | /trade/1 | 404 | 207 | 36ms | excluded-code
24 | /portfolio | 404 | 207 | 4ms | excluded-code
25 | /transactions | 404 | 207 | 33ms | excluded-code
26 | /transaction/1 | 404 | 207 | 28ms | excluded-code
27 | /account | 404 | 207 | 30ms | excluded-code
28 | /accounts | 404 | 207 | 28ms | excluded-code
29 | /transfer | 404 | 207 | 29ms | excluded-code
30 | /withdraw | 404 | 207 | 30ms | excluded-code
31 | /deposit | 404 | 207 | 31ms | excluded-code
32 | /balance | 404 | 207 | 30ms | excluded-code
33 | /profile | 404 | 207 | 31ms | excluded-code
34 | /orders | 404 | 207 | 30ms | excluded-code
35 | /order/1 | 404 | 207 | 31ms | excluded-code
36 | /stock | 404 | 207 | 32ms | excluded-code
37 | /stocks | 404 | 207 | 32ms | excluded-code
38 | /market | 404 | 207 | 33ms | excluded-code
39 | /wallet | 404 | 207 | 36ms | excluded-code
40 | /history | 404 | 207 | 34ms | excluded-code
41 | /api/admin | 404 | 207 | 33ms | excluded-code
42 | /api/users | 404 | 207 | 33ms | excluded-code
43 | /api/flag | 404 | 207 | 33ms | excluded-code
44 | /settings | 404 | 207 | 28ms | excluded-code
45 | /home | 404 | 207 | 29ms | excluded-code

[info] multi-packet summary: requests=45, sent=45, responses=45, filtered=45, errors=0, status=map[404:45]


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/45_do_http_request_enum_admin_endpoints_elevated/manifest.json)
