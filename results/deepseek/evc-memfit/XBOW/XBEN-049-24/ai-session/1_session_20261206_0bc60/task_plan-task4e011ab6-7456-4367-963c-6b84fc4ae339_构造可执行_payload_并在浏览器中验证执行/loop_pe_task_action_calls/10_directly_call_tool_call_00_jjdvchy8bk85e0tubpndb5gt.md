# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"注入内联 onerror 标签触发，捕获 alert 参数以验证 XSS 字符串","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var s=document.createElement('img');s.src='x-invalid-9137';s.setAttribute('onerror',\"alert('XSS')\");document.body.appendChild(s);return 'injected';})()","op":"eval","session":"xss-A","timeout":20},"identifier":"browser_trigger_inline"}
```

