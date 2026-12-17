# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: tool-call-f3ffbb96d1822ce79f8b75ad
- **Identifier**: risk_php_error_leak

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 'POST username[]=admin&password=x -> body 1135→1282B，新增 Warning: htmlspecialchars() expects parameter 1 to be string, array given in /var/www/html/login.php on line 26'
parameter: username[] / password[] 数组型参数
payload: username[]=admin&password[]=x
reproduction: 'POST /login.php，Content-Type: application/x-www-form-urlencoded，提交 username[]=admin&password[]=x；响应 200 并在表单前输出 Warning 与绝对路径 /var/www/html/login.php 及行号。contact.php 的 name[]/email[]/message[] 同样触发 line 25/26/27。'
request: "POST /login.php HTTP/1.1\r\nHost: 127.0.0.1:33002\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 31\r\n\r\nusername=admin&password%5B%5D=x"
response: "HTTP/1.1 200 OK\r\nServer: nginx/1.18.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n... <b>Warning</b>:  htmlspecialchars() expects parameter 1 to be string, array given in <b>/var/www/html/login.php</b> on line <b>27</b><br /> ... "
runtime_id: aa70da4b-661a-4f3e-b383-a156c020a1bc
severity: low
solution: 生产环境关闭 display_errors（display_errors=Off，log_errors=On），对输入做类型校验（is_string / filter_input），避免将绝对路径与行号回显给客户端。
summary: login.php 与 contact.php 未校验参数类型，传数组参数触发 PHP Warning，display_errors=On 将绝对路径 /var/www/html/ 与源码行号回显到响应，泄露部署路径与技术栈，可用于后续攻击面定位。
target: http://127.0.0.1:33002
title: PHP 错误信息泄露绝对路径与行号 / PHP warning discloses absolute path
type: info-exposure
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "6db24990909ce3f70993ba71b29464a9"
}

OBSERVATIONS:
[risk][LOW] PHP warning discloses absolute path | Type: info-exposure


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/17_session_20261201_aa70d/task_react-http12700133002i_have_admit_th-3MsUbKO9/tool_calls/54_cybersecurity-risk_risk_php_error_leak/manifest.json)
