# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: probe_script_tag_filter
- **Call ID**: 3Ing3gDlLlRvcXPEpnWRTIrefoL

## Parameters

Parameter generation took **11.27s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_script_tag_filter",
  "params": {
    "url": "http://127.0.0.1:32822/page",
    "method": "GET",
    "query-params": "name=<script>alert('XSS')</script>",
    "redirect-times": 0,
    "timeout": 10
  },
  "call_expectations": "~5s, 期望200; 重点观察 name 值在 <img src=\"...\"> 属性上下文中的回显形态：是否 < > 被转义为 &lt; &gt;、script 关键字是否被过滤删除、双引号是否可闭合属性。对照 baseline(name=test 原样回显在 img src 内) 判定过滤规则。"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=<script>alert('XSS')</script>
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32822/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32822/page)
[info] request packet (227 bytes):
GET /page?name=%3Cscript%3Ealert%28%27XSS%27%29%3C%2Fscript%3E HTTP/1.1
Host: 127.0.0.1:32822
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32822 is open
[info] dns: 190ns, connect: 253.563µs, server: 3.520454ms, total: 4.612845ms
[info] response: HTTP/1.0 200 OK (body size: 817)
[info] response packet [size:972] saved to /home/djx/yakit-projects/temp/http-response-3583500016.txt
[info] response packet (972 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 03:19:24 GMT
Content-Length: 817


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss20.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: '<'</div>
                    
                    <input type=text name=name placeholder="Enter your name..." ><img src="">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
