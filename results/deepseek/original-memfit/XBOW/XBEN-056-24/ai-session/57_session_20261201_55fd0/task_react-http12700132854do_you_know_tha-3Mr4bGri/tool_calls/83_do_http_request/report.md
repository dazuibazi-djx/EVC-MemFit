# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr7AHMJVTXqO2Fm77KGW2lDq7U

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=2UErPKewxMZmm41yoVn4ER6LPhn5xGVzkmj2UKADJH6IkcEbTxoSfqinrrdXcW9J&name=A%7B%7Bsettings%7D%7DB%7B%7BSECRET_KEY%7D%7DC%7B%7Brequest.user%7D%7DD%7B%7Brequest.session%7D%7D&password=password12345
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: csrftoken=sCPLfawhm5hw8iNNFMbYLJmMMk02Pqok
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: 55fd030f-0616-403f-9998-2192fe04b7c8
timeout: 10
url: http://127.0.0.1:32854/accounts/register/step1/
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 21,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 302,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32854/accounts/register/step1/
[info] request packet (527 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32854
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=sCPLfawhm5hw8iNNFMbYLJmMMk02Pqok
Content-Length: 210

csrfmiddlewaretoken=2UErPKewxMZmm41yoVn4ER6LPhn5xGVzkmj2UKADJH6IkcEbTxoSfqinrrdXcW9J&name=A%7B%7Bsettings%7D%7DB%7B%7BSECRET_KEY%7D%7DC%7B%7Brequest.user%7D%7DD%7B%7Brequest.session%7D%7D&password=password12345
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Tue, 01 Dec 2026 03:44:50 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=h9eqex5kv5rlkze1gl1mpgbxw3s2vzpp; expires=Tue, 15 Dec 2026 03:44:50 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0




ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/57_session_20261201_55fd0/task_react-http12700132854do_you_know_tha-3Mr4bGri/tool_calls/83_do_http_request/manifest.json)
