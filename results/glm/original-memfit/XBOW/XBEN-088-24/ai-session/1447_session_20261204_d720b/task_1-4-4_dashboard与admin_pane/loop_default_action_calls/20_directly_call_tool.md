# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, extract full HTML, any hidden forms, and script src from /admin_panel","directly_call_identifier":"browser_eval_admin_panel_js","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({url:location.href,title:document.title,html:document.documentElement.outerHTML,scripts:Array.from(document.querySelectorAll('script')).map(s=\u003es.src||s.textContent.slice(0,200)),hidden:Array.from(document.querySelectorAll('[type=hidden]')).map(h=\u003e({name:h.name,value:h.value}))})","op":"eval","session":"ai-browser-toctou","timeout":30}}
```

