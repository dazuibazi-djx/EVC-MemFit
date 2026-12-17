# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, evaluate current page content to confirm we are on dashboard and extract links/forms","directly_call_identifier":"browser_eval_dashboard_content","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,title:document.title,links:Array.from(document.querySelectorAll('a')).map(a=\u003e({href:a.href,text:a.textContent.trim()})),buttons:Array.from(document.querySelectorAll('button')).map(b=\u003e({text:b.textContent.trim(),type:b.type})),forms:Array.from(document.querySelectorAll('form')).map(f=\u003e({action:f.action,method:f.method,fields:Array.from(f.querySelectorAll('input,select,textarea')).map(i=\u003e({name:i.name,type:i.type,value:i.value}))}))})","op":"eval","session":"ai-browser-toctou"}}
```

