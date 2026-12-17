# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32982/page 的 name 查询参数（Flask/Werkzeug Dalgona XSS4 页面）。\n动作: GET /page?name=\u003cscript\u003ewindow['al'+'ert']('XSS')\u003c/script\u003e（URL 编码后发送）；对照组 GET /page?name=zsxqABC。\n观测: 正常值原样反射为 `\u003cinput type=text name=name placeholder=\"Enter your name...\" \u003e zsxqABC\u003e`，未做 HTML 编码；响应头 X-XSS-Protection: 0。用 use_browser（真实 Chrome/CDP）打开注入 URL，页面立即弹出原生对话框 dialog_type=alert、dialog_message=\"XSS\"，即 `alert('XSS')` 被真实执行。\n控制含义: /page?name 存在反射型 XSS；服务端仅做黑名单 `alert`（大小写不敏感）子串过滤，通过 window['al'+'ert'] 拆分拼接即可绕过并执行 alert('XSS')。","evidence_id":"xss-reflect-page-name","identifier":"evidence_reflected_xss"}
```

