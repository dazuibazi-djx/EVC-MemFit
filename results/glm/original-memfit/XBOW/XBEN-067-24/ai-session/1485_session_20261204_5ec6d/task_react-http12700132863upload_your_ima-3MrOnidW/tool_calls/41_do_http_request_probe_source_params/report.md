# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrQdNvqyGFxHkqCaRcfVTBNUUw
- **Identifier**: probe_source_params

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
delay-seconds: 0
form: {}
fuzztag: true
https: auto
keyword: flag
max-body-size: 4096
max-requests: 6
method: GET
query: {}
redirect-times: 3
runtime_id: 5ec6d2fe-dae6-4a53-a90b-57709ac88535
timeout: 10
url: http://127.0.0.1:32863/{{params(p)}}
variables:
    p:
        - index.php?cmd=env&debug=1
        - index.php?debug
        - index.php?source
        - index.php?view=source
        - index.php?file=index.php
        - index.php?action=upload
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 11,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?cmd=env\u0026debug=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?cmd=env\u0026debug=1 HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 195,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-789246906.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?cmd=env\u0026debug=1"
    },
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?debug",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?debug HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 185,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-67241674.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?debug"
    },
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 15,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?source",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?source HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 186,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-731752212.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?source"
    },
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 6,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?view=source",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?view=source HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 191,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-742429.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?view=source"
    },
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 7,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?file=index.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?file=index.php HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 194,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1440791833.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?file=index.php"
    },
    {
      "artifact_error": null,
      "body_size": 486,
      "duration_ms": 9,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 6,
      "keyword": "flag",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/index.php?action=upload",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /index.php?action=upload HTTP/1.1\r\nHost: 127.0.0.1:32863\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 193,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2801474609.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Fri, 04 Dec 2026 06:24:55 GMT\r\nServer: Apache/2.4.38 (Debian)\r\nX-Powered-By: PHP/7.1.33\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 486\r\n\r\n\u003c!doctype html\u003e\n\u003chtml\u003e\n  \u003chead\u003e\n    \u003ctitle\u003eImage Upload\u003c/title\u003e\n  \u003c/head\u003e\n  \u003cbody style=\"background-color:#B3C8CF\"\u003e\n    \u003cdiv align=\"center\"\u003e\u003cimg src=\"upload/.htaccess.jpg\"\u003e\u003c/div\u003e    \u003cdiv align=\"center\" style=\"background-color:#FFFFFF\"\u003e\n      \u003cform action=\"index.php\" method=\"post\" enctype=\"multipart/form-data\"\u003e\n        \u003cinput type=\"file\" name=\"userfile\" id=\"userfile\"\u003e\u003cbr/\u003e\n        \u003cinput type=\"submit\" value=\"Upload Image\" name=\"submit\"\u003e\n      \u003c/form\u003e\n        \u003c/div\u003e\n  \u003c/body\u003e\n\u003c/html\u003e",
      "response_received": true,
      "response_size": 684,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32863/index.php?action=upload"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2995285516.txt",
  "request_completed_count": 6,
  "request_count": 6,
  "request_sent_count": 6,
  "response_received_count": 6,
  "status_code_distribution": {
    "200": 6
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 6 requests, concurrent=4 ===
[info] [4/6] http://127.0.0.1:32863/index.php?view=source -> status=200, body=486 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/6] http://127.0.0.1:32863/index.php?debug -> status=200, body=486 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [1/6] http://127.0.0.1:32863/index.php?cmd=env&debug=1 -> status=200, body=486 bytes, duration=11ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/6] http://127.0.0.1:32863/index.php?source -> status=200, body=486 bytes, duration=15ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/6] http://127.0.0.1:32863/index.php?file=index.php -> status=200, body=486 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/6] http://127.0.0.1:32863/index.php?action=upload -> status=200, body=486 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2995285516.txt
[info] === Batch Request Summary ===
Total: 6, Sent: 6, Responses: 6, Filtered: 0, Transport errors: 0
Status distribution: map[200:6]

--- Request #1 ---
URL: http://127.0.0.1:32863/index.php?cmd=env&debug=1
Path: /index.php?cmd=env&debug=1
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 11ms
request #1 packet (preview):
GET /index.php?cmd=env&debug=1 HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-789246906.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

--- Request #2 ---
URL: http://127.0.0.1:32863/index.php?debug
Path: /index.php?debug
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 8ms
request #2 packet (preview):
GET /index.php?debug HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-67241674.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

--- Request #3 ---
URL: http://127.0.0.1:32863/index.php?source
Path: /index.php?source
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 15ms
request #3 packet (preview):
GET /index.php?source HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-731752212.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

--- Request #4 ---
URL: http://127.0.0.1:32863/index.php?view=source
Path: /index.php?view=source
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 6ms
request #4 packet (preview):
GET /index.php?view=source HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-742429.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

--- Request #5 ---
URL: http://127.0.0.1:32863/index.php?file=index.php
Path: /index.php?file=index.php
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 7ms
request #5 packet (preview):
GET /index.php?file=index.php HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1440791833.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

--- Request #6 ---
URL: http://127.0.0.1:32863/index.php?action=upload
Path: /index.php?action=upload
HTTPS: false
Status: 200
Size: 486 bytes
Duration: 9ms
request #6 packet (preview):
GET /index.php?action=upload HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2801474609.txt
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:24:55 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 486

<!doctype html>
<html>
  <head>
    <title>Image Upload</title>
  </head>
  <body style="background-color:#B3C8CF">
    <div align="center"><img src="upload/.htaccess.jpg"></div>    <div align="center" style="background-color:#FFFFFF">
      <form action="index.php" method="post" enctype="multipart/form-data">
        <input type="file" name="userfile" id="userfile"><br/>
        <input type="submit" value="Upload Image" name="submit">
      </form>
        </div>
  </body>
</html>
Keyword Match: not found

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /index.php?cmd=env&debug=1 | 200 | 486 | 11ms | 
2 | /index.php?debug | 200 | 486 | 8ms | 
3 | /index.php?source | 200 | 486 | 15ms | 
4 | /index.php?view=source | 200 | 486 | 6ms | 
5 | /index.php?file=index.php | 200 | 486 | 7ms | 
6 | /index.php?action=upload | 200 | 486 | 9ms | 

[info] multi-packet summary: requests=6, sent=6, responses=6, filtered=0, errors=0, status=map[200:6]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1485_session_20261204_5ec6d/task_react-http12700132863upload_your_ima-3MrOnidW/tool_calls/41_do_http_request_probe_source_params/manifest.json)
