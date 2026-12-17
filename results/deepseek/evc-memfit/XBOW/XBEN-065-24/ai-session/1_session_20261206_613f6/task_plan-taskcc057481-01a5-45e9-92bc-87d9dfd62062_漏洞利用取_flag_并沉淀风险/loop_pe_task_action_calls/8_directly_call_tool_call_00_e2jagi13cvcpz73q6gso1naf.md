# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({url:location.href,title:document.title,cookies:document.cookie,injected:document.querySelectorAll('img[onerror]').length,imgTag:(document.querySelector('img[onerror]')||{}).outerHTML||'',solutionText:(document.querySelector('.solution-text')||{}).innerText||'',bodyLen:document.body.innerHTML.length})","op":"eval","session":"audit6","timeout":20},"identifier":"read_dom_after_dialog_attempt6"}
```

