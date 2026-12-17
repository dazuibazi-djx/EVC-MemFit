# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32870/page（Dalgona Challenges XSS 挑战，Werkzeug/Python 2.7，X-XSS-Protection: 0）。GET /page?name= 存在反射型 XSS 注入点，输入回显在 \u003cinput name=name\u003e 标签之后。服务端黑名单过滤 'alert' 字符串（含 alert 的任意载体均返回 \"Sorry you can't use: 'alert'\"）。payload: name=\u003cimg src=x onerror=confirm('XSS')\u003e 成功触发含大写字符串 'XSS' 的弹窗绕过过滤，服务端返回 \"Congratulations! Here is the flag: flag{2fba7376-856b-4b60-8eeb-c54c23186622}\"（响应 1166 字节，success_circle.png）。控制含义: flag 已获取，任务验收达成。","evidence_id":"xss-dalgona-flag","identifier":"save_xss_flag"}
```

