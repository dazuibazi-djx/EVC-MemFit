# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if any JS global variable or hidden DOM element contains flag after page load in browser context","directly_call_identifier":"browser_eval_check_global_vars","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({title:document.title,cookies:document.cookie,bodyText:document.body.innerText.slice(0,500),hidden:document.querySelectorAll('[style*=display\\\\:none],[style*=visibility\\\\:hidden],[hidden]').length,scripts:Array.from(document.scripts).map(s=\u003es.src||s.textContent.slice(0,100)),globals:Object.keys(window).filter(k=\u003ek.toLowerCase().includes('flag')||k.toLowerCase().includes('ctf')||k.toLowerCase().includes('star')||k.toLowerCase().includes('win'))})","op":"eval","session":"ai-browser3"}}
```

