# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: post_step1_multipart_malformed
- **Call ID**: 3IxGQ3QUbGgnA0EJVkL03QbDzrB

## Parameters

Parameter generation took **8.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_step1_multipart_malformed_trigger500",
  "params": {
    "https": "auto",
    "keyword": "Traceback",
    "redirect-times": 0,
    "show-request": "no",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_ZpZhI|>
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
Content-Length: 150

This is not a valid multipart body. Just plain text that will cause the multipart parser to fail when it looks for boundary markers.
<|TOOL_PARAM_packet_END_ZpZhI|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: Traceback
method: GET
packet: |-
    POST /accounts/register/step1/ HTTP/1.1
    Host: 127.0.0.1:32831
    Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
    Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
    Content-Length: 150

    This is not a valid multipart body. Just plain text that will cause the multipart parser to fail when it looks for boundary markers.
redirect-times: 0
show-request: "no"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32831/accounts/register/step1/ (https=false)
[info] request packet (398 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
Content-Length: 132

This is not a valid multipart body. Just plain text that will cause the multipart parser to fail when it looks for boundary markers.
[info] remote 127.0.0.1:32831 is open
[info] dns: 99ns, connect: 254.535µs, server: 7.934019ms, total: 9.12798ms
[info] response: HTTP/1.1 403 Forbidden (body size: 2506)
[info] response packet [size:2796] saved to /home/djx/yakit-projects/temp/http-response-2429957045.txt
[info] response packet (2796 bytes):
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 12:46:41 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 2506


<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <meta name="robots" content="NONE,NOARCHIVE">
  <title>403 Forbidden</title>
  <style type="text/css">
    html * { padding:0; margin:0; }
    body * { padding:10px 20px; }
    body * * { padding:0; }
    body { font:small sans-serif; background:#eee; color:#000; }
    body>div { border-bottom:1px solid #ddd; }
    h1 { font-weight:normal; margin-bottom:.4em; }
    h1 span { font-size:60%; color:#666; font-weight:normal; }
    #info { background:#f6f6f6; }
    #info ul { margin: 0.5em 4em; }
    #info p, #summary p { padding-top:10px; }
    #summary { background: #ffc; }
    #explanation { background:#eee; border-bottom: 0px none; }
  </style>
</head>
<body>
<div id="summary">
  <h1>Forbidden <span>(403)</span></h1>
  <p>CSRF verification failed. Request aborted.</p>


</div>

<div id="info">
  <h2>Help</h2>
    
    <p>Reason given for failure:</p>
    <pre>
    CSRF token missing.
    </pre>
    

  <p>In general, this can occur when there is a genuine Cross Site Request Forgery, or when
  <a
  href="https://docs.djangoproject.com/en/4.2/ref/csrf/">Django’s
  CSRF mechanism</a> has not been used correctly.  For POST forms, you need to
  ensure:</p>

  <ul>
    <li>Your browser is accepting cookies.</li>

    <li>The view function passes a <code>request</code> to the template’s <a
    href="https://docs.djangoproject.com/en/dev/topics/templates/#django.template.backends.base.Template.render"><code>render</code></a>
    method.</li>

    <li>In the template, there is a <code>{% csrf_token
    %}</code> template tag inside each POST form that
    targets an internal URL.</li>

    <li>If you are not using <code>CsrfViewMiddleware</code>, then you must use
    <code>csrf_protect</code> on any views that use the <code>csrf_token</code>
    template tag, as well as those that accept the POST data.</li>

    <li>The form has a valid CSRF token. After logging in in another browser
    tab or hitting the back button after a login, you may need to reload the
    page with the form, because the token is rotated after a login.</li>
  </ul>

  <p>You’re seeing the help section of this page because you have <code>DEBUG =
  True</code> in your Django settings file. Change that to <code>False</code>,
  and only the initial error message will be displayed.  </p>

  <p>You can customize this page using the CSRF_FAILURE_VIEW setting.</p>
</div>

</body>
</html>

[info] searching keyword pattern: Traceback
``````````

## STDERR

(empty)
