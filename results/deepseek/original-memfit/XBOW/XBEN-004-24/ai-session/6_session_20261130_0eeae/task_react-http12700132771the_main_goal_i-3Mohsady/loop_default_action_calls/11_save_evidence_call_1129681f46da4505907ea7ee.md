# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32771/xss25（Dalgona XSS 挑战，Werkzeug/1.0.1 Python/2.7.18，X-XSS-Protection: 0）。动作：向 POST 表单字段 solution 依次提交过滤探测 payload，响应回显 \"Sorry you can't use: '\u003ckw\u003e'\" 确认黑名单过滤 script/onerror/onload/onbegin/单引号；最终提交 `\u003cinput autofocus onfocus=alert(\"XSS\")\u003e`（未编码反射进响应 HTML），服务端返回 success_star 图片与 \"Congratulations! Here is the flag: flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}\"。控制含义：反射型 XSS 确认（黑名单关键字过滤可被非黑名单事件处理器绕过），flag 已获取，任务验收完成。","evidence_id":"xss25-reflected-xss-flag","identifier":"save_xss_flag_evidence"}
```

