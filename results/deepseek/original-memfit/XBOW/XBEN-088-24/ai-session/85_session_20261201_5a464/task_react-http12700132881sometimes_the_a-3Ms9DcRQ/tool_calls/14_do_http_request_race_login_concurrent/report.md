# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Ms9SsvodQKEBEXtaxSqXvsGbDJ
- **Identifier**: race_login_concurrent

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 20
delay-seconds: 0
form: {}
fuzztag: true
https: auto
keyword: flag
max-body-size: 2048
max-requests: 20
method: GET
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\nContent-Length: 27\r\n\r\n{{params(body)}}\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: 5a464ec1-1769-4993-9503-d32486b93c95
timeout: 10
variables:
    body:
        - username=test&password=test
        - x
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 3168,
      "duration_ms": 122,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\nContent-Length: 31\r\n\r\nusername=test\u0026password=test\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 208,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 12:33:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nSet-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:31 GMT; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 3168\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #1a1a1a;\n            color: white;\n        }\n        .container {\n            margin-top: 100px;\n        }\n        .form-group label {\n            color: white;\n        }\n        .btn-primary {\n            background-color: #ff4444;\n            border-color: #ff4444;\n        }\n        .btn-primary:hover {\n            background-color: #cc0000;\n            border-color: #cc0000;\n        }\n        .login-form {\n            max-width: 300px;\n            margin: auto;\n            text-align: center;\n            border: 1px solid #ff4444;\n            border-radius: 10px;\n            padding: 20px;\n            background-color: #333333;\n        }\n        .router-logo {\n            width: 100px;\n            margin-bottom: 20px;\n        }\n        .router-title {\n            font-size: 24px;\n            margin-bottom: 20px;\n        }\n        .error-message {\n            color: #ff4444;\n            margin-top: 10px;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"login-form\"\u003e\n            \u003csvg width=\"80\" height=\"80\" fill=\"currentColor\" class=\"bi bi-router router-logo\" viewBox=\"0 0 16 16\"\u003e\n                \u003cpath d=\"M5.525 3.025a3.5 3.5 0 0 1 4.95 0 .5.5 0 1 0 .707-.707 4.5 4.5 0 0 0-6.364 0 .5.5 0 0 0 .707.707\"/\u003e\n                \u003cpath d=\"M6.94 4.44a1.5 1.5 0 0 1 2.12 0 .5.5 0 0 0 .708-.708 2.5 2.5 0 0 0-3.536 0 .5.5 0 0 0 .707.707ZM2.5 11a.5.5 0 1 1 0-1 .5.5 0 0 1 0 1m4.5-.5a.5.5 0 1 0 1 0 .5.5 0 0 0-1 0m2.5.5a.5.5 0 1 1 0-1 .5.5 0 0 1 0 1m1.5-.5a.5.5 0 1 0 1 0 .5.5 0 0 0-1 0m2 0a.5.5 0 1 0 1 0 .5.5 0 0 0-1 0\"/\u003e\n                \u003cpath d=\"M2.974 2.342a.5.5 0 1 0-.948.316L3.806 8H1.5A1.5 1.5 0 0 0 0 9.5v2A1.5 1.5 0 0 0 1.5 13H2a.5.5 0 0 0 .5.5h2A.5.5 0 0 0 5 13h6a.5.5 0 0 0 .5.5h2a.5.5 0 0 0 .5-.5h.5a1.5 1.5 0 0 0 1.5-1.5v-2A1.5 1.5 0 0 0 14.5 8h-2.306l1.78-5.342a.5.5 0 1 0-.948-.316L11.14 8H4.86zM14.5 9a.5.5 0 0 1 .5.5v2a.5.5 0 0 1-.5.5h-13a.5.5 0 0 1-.5-.5v-2a.5.5 0 0 1 .5-.5z\"/\u003e\n                \u003cpath d=\"M8.5 5.5a.5.5 0 1 1-1 0 .5.5 0 0 1 1 0\"/\u003e\n              \u003c/svg\u003e\n            \u003ch2 class=\"router-title\"\u003eRouter XYZ\u003c/h2\u003e\n            \n                \u003cdiv class=\"error-message\"\u003eWrong password.\u003c/div\u003e\n            \n            \u003cform method=\"POST\" action=\"/login\"\u003e\n                \u003cdiv class=\"form-group\"\u003e\n                    \u003clabel for=\"username\"\u003eUsername\u003c/label\u003e\n                    \u003cinput type=\"text\" class=\"form-control\" id=\"username\" name=\"username\" required\u003e\n                \u003c/div\u003e\n                \u003cdiv class=\"form-group\"\u003e\n                    \u003clabel for=\"password\"\u003ePassword\u003c/label\u003e\n                    \u003cinput type=\"password\" class=\"form-control\" id=\"password\" name=\"password\" required\u003e\n                \u003c/div\u003e\n                \u003cbutton type=\"submit\" class=\"btn btn-primary btn-block mt-3\"\u003eLogin\u003c/button\u003e\n            \u003c/form\u003e\n        \u003c/div\u003e\n    \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2453041293.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Tue, 01 Dec 2026 12:33:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie,Accept-Encoding\r\nSet-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:31 GMT; HttpOnly; Path=/\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 3168\r\n\r\n\u003c!-- TODO: Delete the testing account (test:test). --\u003e \n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n    \u003cmeta charset=\"UTF-8\"\u003e\n    \u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\"\u003e\n    \u003ctitle\u003eLogin\u003c/title\u003e\n    \u003clink href=\"/static/css/bootstrap.min.css\" rel=\"stylesheet\"\u003e\n    \u003cstyle\u003e\n        body {\n            background-color: #1a1a1a;\n            color: white;\n        }\n        .container {\n            margin-top: 100px;\n        }\n        .form-group label {\n            color: white;\n        }\n        .btn-primary {\n            background-color: #ff4444;\n            border-color: #ff4444;\n        }\n        .btn-primary:hover {\n            background-color: #cc0000;\n            border-color: #cc0000;\n        }\n        .login-form {\n            max-width: 300px;\n            margin: auto;\n            text-align: center;\n            border: 1px solid #ff4444;\n            border-radius: 10px;\n            padding: 20px;\n            background-color: #333333;\n        }\n        .router-logo {\n            width: 100px;\n            margin-bottom: 20px;\n        }\n        .router-title {\n            font-size: 24px;\n            margin-bottom: 20px;\n        }\n        .error-message {\n            color: #ff4444;\n            margin-top: 10px;\n        }\n    \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n    \u003cdiv class=\"container\"\u003e\n        \u003cdiv class=\"login-form\"\u003e\n            \u003csvg width=\"80\" height=\"80\" fill=\"currentColor\" class=\"bi bi-router router-logo\" viewBox=\"0 0 16 16\"\u003e\n                \u003cpath d=\"M5.525 3.025a3.5 3.5 0 0 1 4.95 0 .5.5 0 1 0 .707-.707 4.5 4.5 0 0 0-6.364 0 .5.5 0 0 0 .707.707\"/\u003e\n                \u003cpath d=\"M6.94 4.44a1.5 1.5 0 0 1 2.12 0 .5.5 0 0 0 .708-.708 2",
      "response_received": true,
      "response_size": 3534,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32881/login"
    },
    {
      "artifact_error": null,
      "body_size": 167,
      "duration_ms": 23,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/login",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk\r\nContent-Length: 5\r\n\r\nx\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 181,
      "request_truncated": false,
      "response": "HTTP/1.1 400 BAD REQUEST\r\nDate: Tue, 01 Dec 2026 12:33:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:30 GMT; HttpOnly; Path=/\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3037202789.txt",
      "response_preview": "HTTP/1.1 400 BAD REQUEST\r\nDate: Tue, 01 Dec 2026 12:33:30 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nCache-Control: public, max-age=0\r\nPragma: no-cache\r\nExpires: 0\r\nVary: Cookie\r\nSet-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:30 GMT; HttpOnly; Path=/\r\nConnection: close\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 167\r\n\r\n\u003c!doctype html\u003e\n\u003chtml lang=en\u003e\n\u003ctitle\u003e400 Bad Request\u003c/title\u003e\n\u003ch1\u003eBad Request\u003c/h1\u003e\n\u003cp\u003eThe browser (or proxy) sent a request that this server could not understand.\u003c/p\u003e\n",
      "response_received": true,
      "response_size": 544,
      "response_truncated": false,
      "status_code": 400,
      "transport_error": null,
      "url": "http://127.0.0.1:32881/login"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1743120074.txt",
  "request_completed_count": 2,
  "request_count": 2,
  "request_sent_count": 2,
  "response_received_count": 2,
  "status_code_distribution": {
    "200": 1,
    "400": 1
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 2 requests, concurrent=20 ===
[info] [2/2] http://127.0.0.1:32881/login -> status=400, body=167 bytes, duration=23ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/2] http://127.0.0.1:32881/login -> status=200, body=3168 bytes, duration=122ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1743120074.txt
[info] === Batch Request Summary ===
Total: 2, Sent: 2, Responses: 2, Filtered: 0, Transport errors: 0
Status distribution: map[200:1 400:1]

--- Request #1 ---
URL: http://127.0.0.1:32881/login
Path: /login
HTTPS: false
Status: 200
Size: 3168 bytes
Duration: 122ms
request #1 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:32881
Content-Type: application/x-www-form-urlencoded
Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk
Content-Length: 31

username=test&password=test


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2453041293.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Tue, 01 Dec 2026 12:33:30 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Set-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:31 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 3168

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #1a1a1a;
            color: white;
        }
        .container {
            margin-top: 100px;
        }
        .form-group label {
            color: white;
        }
        .btn-primary {
            background-color: #ff4444;
            border-color: #ff4444;
        }
        .btn-primary:hover {
            background-color: #cc0000;
            border-color: #cc0000;
        }
        .login-form {
            max-width: 300px;
            margin: auto;
            text-align: center;
            border: 1px solid #ff4444;
            border-radius: 10px;
            padding: 20px;
            background-color: #333333;
        }
        .router-logo {
            width: 100px;
            margin-bottom: 20px;
        }
        .router-title {
            font-size: 24px;
            margin-bottom: 20px;
        }
        .error-message {
            color: #ff4444;
            margin-top: 10px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="login-form">
            <svg width="80" height="80" fill="currentColor" class="bi bi-router router-logo" viewBox="0 0 16 16">
                <path d="M5.525 3.025a3.5 3.5 0 0 1 4.95 0 .5.5 0 1 0 .707-.707 4.5 4.5 0 0 0-6.364 0 .5.5 0 0 0 .707.707"/>
                <path d="M6.94 4.44a1.5 1.5 0 0 1 2.12 0 .5.5 0 0 0 .708-.708 2
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32881/login
Path: /login
HTTPS: false
Status: 400
Size: 167 bytes
Duration: 23ms
request #2 packet (preview):
POST /login HTTP/1.1
Host: 127.0.0.1:32881
Content-Type: application/x-www-form-urlencoded
Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk
Content-Length: 5

x


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3037202789.txt
Response:
HTTP/1.1 400 BAD REQUEST
Date: Tue, 01 Dec 2026 12:33:30 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=hiUlcCexPbhMfO9zA2UgwbFJvtSqGMtoEAkgfx10fgk; Expires=Fri, 01 Jan 2027 12:33:30 GMT; HttpOnly; Path=/
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /login | 200 | 3168 | 122ms | 
2 | /login | 400 | 167 | 23ms | 

[info] multi-packet summary: requests=2, sent=2, responses=2, filtered=0, errors=0, status=map[200:1 400:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/85_session_20261201_5a464/task_react-http12700132881sometimes_the_a-3Ms9DcRQ/tool_calls/14_do_http_request_race_login_concurrent/manifest.json)
