# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsFmyQLQYlkvhaBEZUsGJAuCBI
- **Identifier**: login_capture_cookie

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: user
    username: user
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: 32daa9da-fd3b-4268-bafe-020225dce7f4
save-packet: true
timeout: 10
url: http://127.0.0.1:5003/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 213,
  "duration_ms": 24,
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
[info] request packet (271 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=user&username=user
[info] response: HTTP/1.1 302 FOUND (body size: 213)
[info] request packet [size:271], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-16121163.txt
[info] response packet [size:679] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-454479046.txt
[info] response packet (679 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 13:25:30 GMT
Content-Type: text/html; charset=utf-8
Location: /transactions
Vary: Cookie
Set-Cookie: session=.eJwlzsENwzAIAMBdePcBAWyTZSIwROk3aV5Vd2-l3gT3hm0_6zpgfZ13PWB7Jqxgzm3hDLedvbm0bL5g16ZUSuQyGYVGkQdbJodE0xTE2XlkTvOi6DhcUsSz4x5qi6AMjSphzc5zjjaRk0ULjaLSp4SHBRH8IvdV539D8PkCt8svlw.aw7Kyg.EOBm2hSee_EbR8y4nCv7Bvpysj8; HttpOnly; Path=/
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/transactions">/transactions</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1519_session_20261204_32daa/task_react-http1270015003this_application-3MsFbAIs/tool_calls/12_do_http_request_login_capture_cookie/manifest.json)
