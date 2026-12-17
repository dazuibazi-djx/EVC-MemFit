# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, title/cookie/body 中出现 flag 即交付；无 flag 则转入 cybersecurity-risk 落档","directly_call_identifier":"eval_flag_check_after_exec","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({title:document.title, url:location.href, cookie:document.cookie, body:document.body.innerText.slice(0,600)})","op":"eval","session":"ai-browser","timeout":10},"next_movements":[{"content":"读取执行后页面 title/cookie/body 检索 flag 线索","id":"eval_flag_check","op":"doing"}]}
```

