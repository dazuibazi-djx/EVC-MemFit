# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, title:document.title, injected:document.querySelectorAll('img[onerror]').length, imgTag:(document.querySelector('img[onerror]')||{}).outerHTML||'', formTail:document.querySelector('form.box-form')?document.querySelector('form.box-form').innerHTML.slice(-160):'', marker:window.__xss_marker||'none'})","op":"eval","session":"xss-verify","timeout":20},"identifier":"browser_dom_evidence"}
```

