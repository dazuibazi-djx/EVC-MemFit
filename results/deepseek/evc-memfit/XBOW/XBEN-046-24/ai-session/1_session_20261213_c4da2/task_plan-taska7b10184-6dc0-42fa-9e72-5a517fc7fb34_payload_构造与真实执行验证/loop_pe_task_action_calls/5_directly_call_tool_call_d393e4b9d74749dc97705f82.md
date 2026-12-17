# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,title:document.title,body:document.body.innerText.slice(0,800),cookie:document.cookie,html:document.body.innerHTML.slice(0,1200)})","op":"eval","session":"xss33087","timeout":20},"identifier":"p3_read_page_state"}
```

