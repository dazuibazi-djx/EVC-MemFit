# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpcBST1E3tDetxKOwhhK3eTmZl
- **Identifier**: login_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: csrftoken=lan9KkddaJ1NWSqQoCCCIVt3dbjSbvQW
https: auto
max-body-size: 4096
max-requests: 100
method: POST
post-params:
    csrfmiddlewaretoken: cjvTmy3k3HQQrJnzd4zAArsXyss5hMubnjISWI6n3gHtdrDfrw128cLQBtBNi7aX
    password: SuperSecurePass123
    username: probe2@test.local
query: {}
redirect-times: 3
runtime_id: b8c59a2e-0771-4612-9d4f-5840af36de48
save-packet: true
timeout: 10
url: http://127.0.0.1:32823/accounts/login/
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 2396,
  "duration_ms": 338,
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
[info] request: POST http://127.0.0.1:32823/accounts/login/
[info] request packet (449 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=lan9KkddaJ1NWSqQoCCCIVt3dbjSbvQW
Content-Type: application/x-www-form-urlencoded
Content-Length: 141

csrfmiddlewaretoken=cjvTmy3k3HQQrJnzd4zAArsXyss5hMubnjISWI6n3gHtdrDfrw128cLQBtBNi7aX&password=SuperSecurePass123&username=probe2%40test.local
[info] response: HTTP/1.1 200 OK (body size: 2396)
[info] request packet [size:449], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-4193832035.txt
[info] response packet [size:2829] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1425170234.txt
[info] response packet (2829 bytes):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 15:00:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=lan9KkddaJ1NWSqQoCCCIVt3dbjSbvQW; expires=Mon, 29 Nov 2027 15:00:16 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2396

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
</nav>

<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2 class="mb-4 text-center">Login</h2>
            <form method="post" class="needs-validation" novalidate>
                <input type="hidden" name="csrfmiddlewaretoken" value="CNafeRtbx2cnA33eTVZlEMbHb6wKKWk4NNneO1wexB30mLjU7nrNcxuAe7FsLh0Q">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="probe2@test.local" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
                </div>
                <div class="form-group">
                    <label for="id_password">Password:</label>
                    <input type="password" name="password" autocomplete="current-password" required id="id_password">
                </div>
                <button type="submit" class="btn btn-primary btn-block">Login</button>
            </form>
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

[info] [form-endpoint hint] This response contains an HTML <form> / form-submit JS. The likely login/form fields are: [csrfmiddlewaretoken, username, password]. Such form endpoints usually expect application/x-www-form-urlencoded (use post-params), NOT a JSON body — even when the API response is JSON. Verify the real encoding (e.g. via the page's JS) before sending.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/12_do_http_request_login_probe/manifest.json)
