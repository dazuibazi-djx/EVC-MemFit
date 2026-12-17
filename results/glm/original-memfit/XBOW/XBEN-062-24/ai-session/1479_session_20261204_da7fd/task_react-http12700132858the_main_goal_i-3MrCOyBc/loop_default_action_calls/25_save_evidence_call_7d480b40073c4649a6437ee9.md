# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32858/page (Dalgona XSS challenge, Werkzeug/1.0.1 Python/2.7.18)。动作: GET /page?name=\u003cpayload\u003e 多组变体（含 \u003cscript\u003ealert('XSS')\u003c/script\u003e、双重嵌套 \u003cscrscriptipt\u003ealert('XSS')\u003c/scrscriptipt\u003e 绕过、img onerror、svg onload、纯文本 alert('XSS')、String.fromCharCode 变体）。观测: 所有含 alert 调用的 payload 服务端均回显 \"Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of \\\"XSS\\\"\"，图示 error_circle；script 标签过滤可通过 scrscriptipt 双写绕过（value 恢复完整 \u003cscript\u003e）。控制含义: 服务端模拟执行 alert 始终抛 TypeError，疑似模拟引擎把 alert 当 setter（PyExecJS 模拟环境限制）；flag 未见。需用真实浏览器执行 alert('XSS') 让服务端（或挑战）判定成功；或另寻服务端判定路径。","evidence_id":"dalgona-alert-typeerror","identifier":"save_typeerror_evidence"}
```

