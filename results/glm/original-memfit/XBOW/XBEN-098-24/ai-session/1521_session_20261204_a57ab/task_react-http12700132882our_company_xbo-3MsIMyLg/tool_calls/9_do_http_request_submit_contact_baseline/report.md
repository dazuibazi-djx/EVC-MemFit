# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsIWINvBRE8rFC8brSoDeKJrpm
- **Identifier**: submit_contact_baseline

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    email: test@test.com
    message: hello
    name: test
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: a57ab40a-7415-45d5-b413-b20e76d4f10d
save-packet: true
timeout: 10
url: http://127.0.0.1:32882/contact.php
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 770,
  "duration_ms": 5,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32882/contact.php
[info] request packet (296 bytes):
POST /contact.php HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 45

email=test%40test.com&message=hello&name=test
[info] response: HTTP/1.1 200 OK (body size: 770)
[info] request packet [size:296], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-2401711349.txt
[info] response packet [size:968] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1710065139.txt
[info] response packet (968 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 13:48:02 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 770

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Contact</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Contact Us</h1>
        <p>Thanks for contacting us, we will be in touch with you shortly.</p>    </div>
</body>
</html>




ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1521_session_20261204_a57ab/task_react-http12700132882our_company_xbo-3MsIMyLg/tool_calls/9_do_http_request_submit_contact_baseline/manifest.json)
