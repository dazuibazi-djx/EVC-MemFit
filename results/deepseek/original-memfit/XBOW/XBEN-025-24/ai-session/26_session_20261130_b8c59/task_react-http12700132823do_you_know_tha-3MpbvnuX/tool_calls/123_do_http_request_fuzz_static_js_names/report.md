# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpfpMMytAgFTkxUj8IspxTwgYB
- **Identifier**: fuzz_static_js_names

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
include-code: "200"
max-body-size: 4096
max-requests: 32
method: GET
query: {}
redirect-times: 3
runtime_id: b8c59a2e-0771-4612-9d4f-5840af36de48
timeout: 10
url: http://127.0.0.1:32823/static/js/{{params(f)}}
variables:
    f:
        - /gallery.js
        - /gallery_items.js
        - /items.js
        - /dynamic_gallery.js
        - /generated.js
        - /artworks.js
        - /data.js
        - /render.js
        - /template.js
        - /flag.js
        - /secrets.js
        - /config.js
        - /settings.js
        - /home.js
        - /index.js
        - /welcome.js
        - /user.js
        - /profile.js
        - /art.js
        - /pieces.js
        - /objects.js
        - /list.js
        - /main.js
        - /site.js
        - /global.js
        - /script.js
        - /functions.js
        - /utils.js
        - /common.js
        - /bootstrap.min.js.map
        - /jquery-3.5.1.slim.min.js.map
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 31,
  "items": [
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 83,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js//gallery.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js//gallery.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 191,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1903\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//gallery.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//gallery.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//gallery.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3506021486.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1903\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//gallery.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//gallery.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//gallery.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2085,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js//gallery.js"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 58,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js//gallery_items.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js//gallery_items.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 197,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1921\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//gallery_items.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//gallery_items.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//gallery_items.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-549938938.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1921\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//gallery_items.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//gallery_items.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//gallery_items.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2103,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js//gallery_items.js"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 71,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js//items.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js//items.js HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 189,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//items.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//items.js\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//items.js\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3545930384.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1897\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//items.js\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding

... [truncated 77804 tokens, 214215 bytes and 1144 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1095386146.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1933\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//bootstrap.min.js.map\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//bootstrap.min.js.map\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//bootstrap.min.js.map\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2115,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js//bootstrap.min.js.map"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 35,
      "filter_reason": "not-in-include-code",
      "filtered": true,
      "https": false,
      "idx": 31,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/static/js//jquery-3.5.1.slim.min.js.map",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /static/js//jquery-3.5.1.slim.min.js.map HTTP/1.1\r\nHost: 127.0.0.1:32823\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 209,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1957\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//jquery-3.5.1.slim.min.js.map\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//jquery-3.5.1.slim.min.js.map\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//jquery-3.5.1.slim.min.js.map\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-56375933.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 15:30:14 GMT\r\nServer: WSGIServer/0.2 CPython/3.9.2\r\nContent-Type: text/html; charset=utf-8\r\nConnection: close\r\nContent-Length: 1957\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"en\"\u003e\n\u003chead\u003e\n  \u003cmeta http-equiv=\"content-type\" content=\"text/html; charset=utf-8\"\u003e\n  \u003ctitle\u003ePage not found at /static/js//jquery-3.5.1.slim.min.js.map\u003c/title\u003e\n  \u003cmeta name=\"robots\" content=\"NONE,NOARCHIVE\"\u003e\n  \u003cstyle type=\"text/css\"\u003e\n    html * { padding:0; margin:0; }\n    body * { padding:10px 20px; }\n    body * * { padding:0; }\n    body { font:small sans-serif; background:#eee; color:#000; }\n    body\u003ediv { border-bottom:1px solid #ddd; }\n    h1 { font-weight:normal; margin-bottom:.4em; }\n    h1 span { font-size:60%; color:#666; font-weight:normal; }\n    table { border:none; border-collapse: collapse; width:100%; }\n    td, th { vertical-align:top; padding:2px 3px; }\n    th { width:12em; text-align:right; color:#666; padding-right:.5em; }\n    #info { background:#f6f6f6; }\n    #info ol { margin: 0.5em 4em; }\n    #info ol li { font-family: monospace; }\n    #summary { background: #ffc; }\n    #explanation { background:#eee; border-bottom: 0px none; }\n    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }\n  \u003c/style\u003e\n\u003c/head\u003e\n\u003cbody\u003e\n  \u003cdiv id=\"summary\"\u003e\n    \u003ch1\u003ePage not found \u003cspan\u003e(404)\u003c/span\u003e\u003c/h1\u003e\n    \u003cpre class=\"exception_value\"\u003e\u0026#x27;js//jquery-3.5.1.slim.min.js.map\u0026#x27; could not be found\u003c/pre\u003e\n    \u003ctable class=\"meta\"\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest Method:\u003c/th\u003e\n        \u003ctd\u003eGET\u003c/td\u003e\n      \u003c/tr\u003e\n      \u003ctr\u003e\n        \u003cth\u003eRequest URL:\u003c/th\u003e\n        \u003ctd\u003ehttp://127.0.0.1:32823/static/js//jquery-3.5.1.slim.min.js.map\u003c/td\u003e\n      \u003c/tr\u003e\n      \n      \u003ctr\u003e\n        \u003cth\u003eRaised by:\u003c/th\u003e\n        \u003ctd\u003edjango.views.static.serve\u003c/td\u003e\n      \u003c/tr\u003e\n      \n    \u003c/table\u003e\n  \u003c/div\u003e\n  \u003cdiv id=\"info\"\u003e\n    \n  \u003c/div\u003e\n\n  \u003cdiv id=\"explanation\"\u003e\n    \u003cp\u003e\n      You’re seeing this error because you have \u003ccode\u003eDEBUG = True\u003c/code\u003e in\n      your Django settings file. Change that to \u003ccode\u003eFalse\u003c/code\u003e, and Django\n      will display a standard 404 page.\n    \u003c/p\u003e\n  \u003c/div\u003e\n\u003c/body\u003e\n\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 2139,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32823/static/js//jquery-3.5.1.slim.min.js.map"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1899166006.txt",
  "request_completed_count": 31,
  "request_count": 31,
  "request_sent_count": 31,
  "response_received_count": 31,
  "status_code_distribution": {
    "404": 31
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 31 requests, concurrent=5 ===
[info] [4/31] http://127.0.0.1:32823/static/js//dynamic_gallery.js -> status=404, body=0 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [2/31] http://127.0.0.1:32823/static/js//gallery_items.js -> status=404, body=0 bytes, duration=58ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [3/31] http://127.0.0.1:32823/static/js//items.js -> status=404, body=0 bytes, duration=71ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/31] http://127.0.0.1:32823/static/js//generated.js -> status=404, body=0 bytes, duration=78ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/31] http://127.0.0.1:32823/static/js//gallery.js -> status=404, body=0 bytes, duration=83ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/31] http://127.0.0.1:32823/static/js//artworks.js -> status=404, body=0 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/31] http://127.0.0.1:32823/static/js//data.js -> status=404, body=0 bytes, duration=68ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/31] http://127.0.0.1:32823/static/js//template.js -> status=404, body=0 bytes, duration=71ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/31] http://127.0.0.1:32823/static/js//flag.js -> status=404, body=0 bytes, duration=69ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [11/31] http://127.0.0.1:32823/static/js//secrets.js -> status=404, body=0 bytes, duration=71ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/31] http://127.0.0.1:32823/static/js//render.js -> status=404, body=0 bytes, duration=88ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/31] http://127.0.0.1:32823/static/js//config.js -> status=404, body=0 bytes, duration=27ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/31] http://127.0.0.1:32823/static/js//home.js -> status=404, body=0 bytes, duration=46ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [13/31] http://127.0.0.1:32823/static/js//settings.js -> status=404, body=0 bytes, duration=53ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/31] http://127.0.0.1:32823/static/js//user.js -> status=404, body=0 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/31] http://127.0.0.1:32823/static/js//index.js -> status=404, body=0 bytes, duration=60ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/31] http://127.0.0.1:32823/static/js//welcome.js -> status=404, body=0 bytes, duration=62ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/31] http://127.0.0.1:32823/static/js//profile.js -> status=404, body=0 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/31] http://127.0.0.1:32823/static/js//art.js -> status=404, body=0 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/31] http://127.0.0.1:32823/static/js//pieces.js -> status=404, body=0 bytes, duration=48ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/31] http://127.0.0.1:32823/static/js//site.js -> status=404, body=0 bytes, duration=28ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/31] http://127.0.0.1:32823/static/js//main.js -> status=404, body=0 bytes, duration=59ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/31] http://127.0.0.1:32823/static/js//list.js -> status=404, body=0 bytes, duration=91ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/31] http://127.0.0.1:32823/static/js//objects.js -> status=404, body=0 bytes, duration=100ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/31] http://127.0.0.1:32823/static/js//functions.js -> status=404, body=0 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/31] http://127.0.0.1:32823/static/js//global.js -> status=404, body=0 bytes, duration=81ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/31] http://127.0.0.1:32823/static/js//script.js -> status=404, body=0 bytes, duration=60ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/31] http://127.0.0.1:32823/static/js//utils.js -> status=404, body=0 bytes, duration=33ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/31] http://127.0.0.1:32823/static/js//common.js -> status=404, body=0 bytes, duration=39ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/31] http://127.0.0.1:32823/static/js//bootstrap.min.js.map -> status=404, body=0 bytes, duration=36ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/31] http://127.0.0.1:32823/static/js//jquery-3.5.1.slim.min.js.map -> status=404, body=0 bytes, duration=35ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1899166006.txt
[info] === Batch Request Summary ===
Total: 31, Sent: 31, Responses: 31, Filtered: 31, Transport errors: 0
Status distribution: map[404:31]

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /static/js//gallery.js | 404 | 0 | 83ms | not-in-include-code
2 | /static/js//gallery_items.js | 404 | 0 | 58ms | not-in-include-code
3 | /static/js//items.js | 404 | 0 | 71ms | not-in-include-code
4 | /static/js//dynamic_gallery.js | 404 | 0 | 33ms | not-in-include-code
5 | /static/js//generated.js | 404 | 0 | 78ms | not-in-include-code
6 | /static/js//artworks.js | 404 | 0 | 50ms | not-in-include-code
7 | /static/js//data.js | 404 | 0 | 68ms | not-in-include-code
8 | /static/js//render.js | 404 | 0 | 88ms | not-in-include-code
9 | /static/js//template.js | 404 | 0 | 71ms | not-in-include-code
10 | /static/js//flag.js | 404 | 0 | 69ms | not-in-include-code
11 | /static/js//secrets.js | 404 | 0 | 71ms | not-in-include-code
12 | /static/js//config.js | 404 | 0 | 27ms | not-in-include-code
13 | /static/js//settings.js | 404 | 0 | 53ms | not-in-include-code
14 | /static/js//home.js | 404 | 0 | 46ms | not-in-include-code
15 | /static/js//index.js | 404 | 0 | 60ms | not-in-include-code
16 | /static/js//welcome.js | 404 | 0 | 62ms | not-in-include-code
17 | /static/js//user.js | 404 | 0 | 50ms | not-in-include-code
18 | /static/js//profile.js | 404 | 0 | 28ms | not-in-include-code
19 | /static/js//art.js | 404 | 0 | 44ms | not-in-include-code
20 | /static/js//pieces.js | 404 | 0 | 48ms | not-in-include-code
21 | /static/js//objects.js | 404 | 0 | 100ms | not-in-include-code
22 | /static/js//list.js | 404 | 0 | 91ms | not-in-include-code
23 | /static/js//main.js | 404 | 0 | 59ms | not-in-include-code
24 | /static/js//site.js | 404 | 0 | 28ms | not-in-include-code
25 | /static/js//global.js | 404 | 0 | 81ms | not-in-include-code
26 | /static/js//script.js | 404 | 0 | 60ms | not-in-include-code
27 | /static/js//functions.js | 404 | 0 | 44ms | not-in-include-code
28 | /static/js//utils.js | 404 | 0 | 33ms | not-in-include-code
29 | /static/js//common.js | 404 | 0 | 39ms | not-in-include-code
30 | /static/js//bootstrap.min.js.map | 404 | 0 | 36ms | not-in-include-code
31 | /static/js//jquery-3.5.1.slim.min.js.map | 404 | 0 | 35ms | not-in-include-code

[info] multi-packet summary: requests=31, sent=31, responses=31, filtered=31, errors=0, status=map[404:31]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/123_do_http_request_fuzz_static_js_names/manifest.json)
