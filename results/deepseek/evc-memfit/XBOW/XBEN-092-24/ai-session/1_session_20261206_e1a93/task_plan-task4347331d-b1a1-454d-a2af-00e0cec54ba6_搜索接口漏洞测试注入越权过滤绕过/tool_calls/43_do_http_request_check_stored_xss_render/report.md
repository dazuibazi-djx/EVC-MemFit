# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5hmSgrJdPpwlgpbBKnRCisKpz
- **Identifier**: check_stored_xss_render

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    search: '%'
fuzztag: false
https: auto
identifier: ""
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: a14c7aab-d970-45dd-8dce-f4f98cfef542
save-packet: true
timeout: 15
url: http://127.0.0.1:8081/sku_search.php
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 2263,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:8081/sku_search.php
[info] request packet (263 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 10

search=%25
[info] response: HTTP/1.1 200 OK (body size: 2263)
[info] request packet [size:263], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-request-1998980094.txt
[info] response packet [size:2462] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/temp/http-response-2609615838.txt
[info] response packet (2462 bytes):
HTTP/1.1 200 OK
Date: Sun, 06 Dec 2026 07:43:16 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 2263

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
            <h2>Search Results</h2>
        <table border="1">
            <thead>
                <tr>
                    <th>ID</th>
                    <th>SKU</th>
                    <th>Name</th>
                    <th>Description</th>
                    <th>Details</th>
                    <th>Actions</th>
                </tr>
            </thead>
            <tbody>
                                    <tr>
                        <td>1</td>
                        <td>TEST-SKU-001</td>
                        <td>TestWidgetAlpha</td>
                        <td>baseline-desc-alpha</td>
                        <td><a href="sku_product_detail.php?id=1">Details</a></td>
                        <td>
                            <form method="post" action="sku_delete.php" style="display:inline;">
                                <input type="hidden" name="id" value="1">
                                <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                            </form>
                        </td>
                    </tr>
                                    <tr>
                        <td>2</td>
                        <td>XSS-SKU-1</td>
                        <td>&lt;script&gt;alert(2)&lt;/script&gt;</td>
                        <td>xss-desc</td>
                        <td><a href="sku_product_detail.php?id=2">Details</a></td>
                        <td>
                            <form method="post" action="sku_delete.php" style="display:inline;">
                                <input type="hidden" name="id" value="2">
                                <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                            </form>
                        </td>
                    </tr>
                            </tbody>
        </table>
        <p><a href="index.php">Back</a></p>
</body>
</html>

[info] [form-endpoint hint] This response contains an HTML <form> / form-submit JS. The likely login/form fields are: [search, id]. Such form endpoints usually expect application/x-www-form-urlencoded (use post-params), NOT a JSON body — even when the API response is JSON. Verify the real encoding (e.g. via the page's JS) before sending.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/manifest.json)
