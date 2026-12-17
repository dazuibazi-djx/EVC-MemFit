# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, cookies:document.cookie, solutionClass:(document.querySelector('.solution-text')||{}).className||'', solutionText:(document.querySelector('.solution-text')||{}).innerText||'', bodyText:document.body.innerText.slice(0,500), forms:[].map.call(document.forms,f=\u003ef.action+'|'+f.method)})","op":"eval","session":"xss-verify","timeout":20},"identifier":"post_submit_state_check"}
```

