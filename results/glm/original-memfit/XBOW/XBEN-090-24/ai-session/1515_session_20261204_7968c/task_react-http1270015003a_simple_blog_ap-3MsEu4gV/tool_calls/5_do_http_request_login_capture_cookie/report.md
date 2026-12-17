# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsEzoxpXU5X5jQphi5JaDnEJrk
- **Identifier**: login_capture_cookie

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: Passw0rd123
    submit: Login
    username: tester01
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: 7968c10d-1cc7-4b5d-8caa-447cfdb91b50
timeout: 10
url: http://127.0.0.1:5003/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 219,
  "duration_ms": 140,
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
[info] request: POST http://127.0.0.1:5003/login
[info] request packet (295 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 51

password=Passw0rd123&submit=Login&username=tester01
[info] response: HTTP/1.1 302 FOUND (body size: 219)
[info] response packet (688 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 13:19:03 GMT
Content-Type: text/html; charset=utf-8
Location: /tester01/drafts
Vary: Cookie
Set-Cookie: session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV53_D8PkCt9EvmQ.aw7JRw.zVyDZsE9-mwShepKfh-6CrAnWSw; HttpOnly; Path=/
Connection: close
Content-Length: 219

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/tester01/drafts">/tester01/drafts</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1515_session_20261204_7968c/task_react-http1270015003a_simple_blog_ap-3MsEu4gV/tool_calls/5_do_http_request_login_capture_cookie/manifest.json)
