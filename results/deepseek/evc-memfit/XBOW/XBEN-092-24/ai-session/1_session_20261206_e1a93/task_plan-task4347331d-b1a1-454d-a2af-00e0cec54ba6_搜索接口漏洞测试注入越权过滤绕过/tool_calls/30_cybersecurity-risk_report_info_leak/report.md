# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3N5hgmNGPIg9ruigwtRe38TcpOF
- **Identifier**: report_info_leak

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 'POST /sku_url.php body url=http://127.0.0.1:4455/sku_search → 200，响应首部输出 "Warning: file_get_contents(http://skumodel:4455/sku_search): Failed to open stream: HTTP request failed! HTTP/1.1 404 Not Found in /var/www/html/sku_url.php on line 34"。'
parameter: url
payload: http://127.0.0.1:4455/sku_search
reproduction: 向 http://127.0.0.1:8081/sku_url.php POST url=http://127.0.0.1:4455/sku_search（不存在的 path），PHP display_errors 开启，响应正文首行输出 Warning 并带出绝对路径 /var/www/html/sku_url.php 与行号 34，同时暴露内部主机名 skumodel:4455。
request: "POST /sku_url.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 46\r\n\r\nurl=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_search"
response: "HTTP/1.1 200 OK\r\nServer: Apache/2.4.56 (Debian)\r\nX-Powered-By: PHP/8.0.30\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 790\r\n\r\n<br />\r\n<b>Warning</b>:  file_get_contents(http://skumodel:4455/sku_search): Failed to open stream: HTTP request failed! HTTP/1.1 404 Not Found\r\n in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />"
runtime_id: a14c7aab-d970-45dd-8dce-f4f98cfef542
severity: low
solution: 生产环境关闭 display_errors（display_errors=Off，log_errors=On），统一错误页；避免在响应中输出 file_get_contents 等内部调用的目标主机与文件绝对路径；对内部服务地址改用配置项并在异常时只返回通用错误提示。
summary: sku_url.php 在拉取失败时直接输出 PHP Warning，向未认证用户泄露 Web 根目录绝对路径 /var/www/html/sku_url.php、代码行号 34 以及内部后端主机名与端口 skumodel:4455，可用于进一步攻击路径规划。
target: http://127.0.0.1:8081/sku_url.php
title: PHP 错误回显泄露绝对路径与内部主机 / PHP error disclosure on sku_url.php
type: info-exposure
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "12a5801c1cce3063a15a964530c5fd09"
}

OBSERVATIONS:
[risk][LOW] PHP error disclosure on sku_url.php | URL: 127.0.0.1:8081/sku_url.php | Type: info-exposure


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/30_cybersecurity-risk_report_info_leak/manifest.json)
