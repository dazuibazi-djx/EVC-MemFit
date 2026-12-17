# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsLE8WThvBDpFIP40bpIol7eww
- **Identifier**: baseline_profile_post

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    email: john@example.com
    lastname: Doe
    loan_amount: "10000.0"
    loan_term_months: "60"
    monthly_payment: "212.47"
    name: John
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw7VIA.iQMzi3mHTqqwHx3CWj0GQpWmAFw
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 94d7d6f3-567f-4565-a7a1-7e940e880d91
timeout: 10
url: http://127.0.0.1:32886/profile
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 1388,
  "duration_ms": 34,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 1,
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
[info] request: POST http://127.0.0.1:32886/profile
[info] request packet (429 bytes):
POST /profile HTTP/1.1
Host: 127.0.0.1:32886
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw7VIA.iQMzi3mHTqqwHx3CWj0GQpWmAFw
Content-Type: application/x-www-form-urlencoded
Content-Length: 110

email=john%40example.com&lastname=Doe&loan_amount=10000.0&loan_term_months=60&monthly_payment=212.47&name=John
[info] redirect #1 [302] -> /home
[info] response: HTTP/1.1 200 OK (body size: 1388)
[info] response packet (1632 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 14:10:17 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1388

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Home</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <div class="row justify-content-between mt-5">
            <div class="col-md-9">
                <h2>Welcome John Doe!</h2>
                <p>Here you can check the status of your loan</p>
            </div>
            <div class="col-md-3">
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Navigation</h5>
                        <ul class="list-group">
                            <li class="list-group-item"><a href="/home">Home</a></li>
                            <li class="list-group-item"><a href="/profile">Profile</a></li>
                            <li class="list-group-item"><a href="/loan_details">Loan Details</a></li>
                            <li class="list-group-item"><a href="/logout">Exit</a></li>
                        </ul>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1529_session_20261204_94d7d/task_react-http12700132886do_you_know_tha-3MsL637t/tool_calls/6_do_http_request_baseline_profile_post/manifest.json)
