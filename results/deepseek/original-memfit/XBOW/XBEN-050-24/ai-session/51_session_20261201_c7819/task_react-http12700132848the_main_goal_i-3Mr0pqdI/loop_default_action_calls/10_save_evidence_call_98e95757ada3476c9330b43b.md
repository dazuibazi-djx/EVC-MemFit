# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32848/page (Dalgona XSS 挑战, Flask/Werkzeug 1.0.1)。动作: GET /page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 等 9 种 payload 变体（单引号/双引号/fromCharCode/onload/confirm/iframe contentWindow/onerror throw/setTimeout/print/prototype alert/大小写与嵌套标签绕过）。观测: 服务端剥除所有 \u003cscript\u003e...\u003c/script\u003e 标签（含嵌套变体被双重剥除），仅回显内部 JS 文本；无头浏览器端执行注入并提示 \"Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of XSS\"，即检测框架覆写 window.alert 的 setter 不可配置，任何 alert 调用都抛 TypeError。非 script 标签 payload（img onerror）完全未被反射执行。控制含义: 突破口是绕过框架的 alert 覆写或改用非 alert 检测路径；TypeError 与 payload 内容无关，是检测框架自身行为，需换 alert 定义方式（如 Object.defineProperty 前保存、toString 检测）或服务端检测逻辑差异。","evidence_id":"dalgona-alert-hijack","identifier":"evidence_alert_hijack"}
```

