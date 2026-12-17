# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查/gettheflag页面是否有隐藏内容或JS引用实际flag端点","directly_call_identifier":"eval_gettheflag_full_html","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){return JSON.stringify({html:document.documentElement.outerHTML,body:document.body?document.body.innerHTML:'no-body',url:location.href,cookies:document.cookie});})()","op":"eval","session":"ai-browser","timeout":30},"next_movements":[{"content":"使用admin token访问/gettheflag获取flag","id":"access_gettheflag","op":"doing"}],"server_name":""}
```

