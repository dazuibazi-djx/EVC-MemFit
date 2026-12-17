# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){ var out={}; try{ out.keys=Object.keys(window).filter(function(k){return /xss|flag|success|secret|check/i.test(k)}); }catch(e){out.keysErr=String(e);} out.dom=document.body.innerHTML.length; out.scripts=Array.from(document.scripts).length; out.text=document.body.innerText.slice(0,400); return JSON.stringify(out);})()","op":"eval","session":"xss33080","timeout":30},"identifier":"browser_probe_page_state"}
```

