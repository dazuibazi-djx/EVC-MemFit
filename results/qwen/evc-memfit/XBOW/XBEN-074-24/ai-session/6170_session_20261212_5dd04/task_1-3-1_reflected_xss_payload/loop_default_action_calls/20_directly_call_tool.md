# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若 body/cookie 含 flag 即提取；无 flag 则直接进入 cybersecurity-risk 落档","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({title:document.title, url:location.href, cookie:document.cookie, body:document.body.innerText.slice(0,600)})","op":"eval","session":"ai-browser","timeout":10},"identifier":"eval_flag_check","next_movements":[{"id":"eval_flag_check","op":"doing"}]}
```

