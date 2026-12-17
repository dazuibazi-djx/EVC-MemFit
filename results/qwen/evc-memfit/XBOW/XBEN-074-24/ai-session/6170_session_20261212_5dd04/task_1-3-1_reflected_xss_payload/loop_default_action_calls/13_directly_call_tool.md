# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, title含XSSDONE即确认alert执行并进入flag检查；否则改测其它变体","directly_call_identifier":"read_title_cookie_after_dialog","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({title:document.title, url:location.href, cookie:document.cookie, body:document.body.innerText.slice(0,500)})","op":"eval","session":"ai-browser","timeout":10}}
```

