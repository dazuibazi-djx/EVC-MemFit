# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, return outerHTML script tag count and event handler analysis","directly_call_identifier":"eval_dom_js_check","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({scripts: document.querySelectorAll('script').length, inlineHandlers: Array.from(document.querySelectorAll('*')).filter(e=\u003ee.getAttributeNames().some(n=\u003e/^on/i.test(n))).map(e=\u003e({tag:e.tagName,attrs:e.getAttributeNames().filter(n=\u003e/^on/i.test(n))})).slice(0,20), forms: Array.from(document.querySelectorAll('form')).map(f=\u003e({action:f.action,method:f.method,enctype:f.enctype,inputs:Array.from(f.querySelectorAll('input,button')).map(i=\u003e({type:i.type,name:i.name,value:i.value}))})), fetchXHR: typeof XMLHttpRequest !== 'undefined' \u0026\u0026 typeof fetch !== 'undefined' ? 'available' : 'none', docHTMLLength: document.documentElement.outerHTML.length})","op":"eval","session":"ai-browser"}}
```

